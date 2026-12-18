import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import App from '../src/App.svelte'
import { app } from '../src/lib/app.svelte'
import { clear } from '../src/lib/db'
import { characters } from '../src/lib/kana'
import { router } from '../src/lib/router.svelte'
import { sync } from '../src/lib/sync.svelte'
import { MODES, TRACKS, type Card, type Dashboard, type Mode, type Reference, type Stats, type Track } from '../src/lib/types'
import { card, failure, fakeServer, newCard, plan, settings, type FakeServer } from './fake'
import { playback } from './setup'

let server: FakeServer
const user = userEvent.setup()

function dashboard(changes: Partial<Dashboard> = {}, due = 0, fresh = 0): Dashboard {
  const info = (track: Track) => {
    const cells = characters.filter((c) => track !== 'listening' || c.id !== 'wo').map((c) => ({ kanaId: c.id, status: 'new' as const, recall: null }))
    return { total: cells.length, introduced: 0, strong: 0, cells }
  }
  return {
    generatedAt: '2026-12-18T04:00:00Z',
    date: '2026-12-18',
    phase: 'ready',
    plans: Object.fromEntries(MODES.map((m) => [m, plan(due, fresh)])) as Record<Mode, ReturnType<typeof plan>>,
    tracks: Object.fromEntries(TRACKS.map((t) => [t, info(t)])) as Dashboard['tracks'],
    reviewedToday: 0,
    correctToday: 0,
    nextDue: { date: '2026-12-19', count: 4 },
    upcoming: [],
    ...changes,
  }
}
const curve = { decay: -0.5, factor: 19 / 81, retention: 0.9 }
const queue = (cards: Card[]) => (_: never, url: URL) => ({ mode: url.searchParams.get('mode'), generatedAt: '2026-12-18T04:00:00Z', cards, plan: plan(cards.length) })

/** Opens the app at a path, logged in unless the routes say otherwise. */
async function open(path: string, routes: Parameters<typeof fakeServer>[0] = {}) {
  server = fakeServer({ 'GET /api/kana': () => ({ generatedAt: '', curve, cards: [] }), 'GET /api/dashboard': () => dashboard({}, 3, 2), 'GET /api/queue': queue([]), ...routes })
  router.go(path)
  render(App)
  await app.start()
}

beforeEach(async () => {
  await clear()
  sync.reset()
  app.phase = 'loading'
  app.online = true
  app.settings = undefined
  router.go('/nowhere')
})

describe('login', () => {
  const locked = { 'GET /api/session': () => ({ authenticated: false, version: 'test' }) }

  test('asks for a password only, and opens the app', async () => {
    let tried = ''
    await open('/', { ...locked, 'POST /api/login': (b: { password: string }) => ((tried = b.password), { authenticated: true, version: 'test' }) })
    const password = await screen.findByLabelText('Password')
    expect(document.querySelectorAll('input')).toHaveLength(1)
    expect((password as HTMLInputElement).type).toBe('password')
    await user.type(password, 'open sesame{Enter}')
    await screen.findByRole('heading', { name: '3 reviews and 2 new' })
    expect(tried).toBe('open sesame')
  })

  test('shows why a login failed and stays usable', async () => {
    await open('/', {
      ...locked,
      'POST /api/login': () => {
        throw failure(429, 'rate_limited', 'Too many attempts. Try again in 30 seconds.')
      },
    })
    await user.type(await screen.findByLabelText('Password'), 'wrong{Enter}')
    await waitFor(() => expect(screen.getByRole('alert').textContent).toBe('Too many attempts. Try again in 30 seconds.'))
    expect((screen.getByRole('button', { name: 'Log in' }) as HTMLButtonElement).disabled).toBe(false)
  })

  test('returns to the login page when the session expires', async () => {
    await open('/settings')
    await screen.findByRole('heading', { name: 'Settings' })
    server.routes['PATCH /api/settings'] = () => {
      throw failure(401, 'unauthenticated', 'Please log in.')
    }
    await user.click(screen.getByRole('radio', { name: 'Dark' }))
    await screen.findByLabelText('Password')
  })
})

describe('today', () => {
  const states: [string, Partial<Dashboard>, number, number, string, RegExp | null][] = [
    ['brand new', { phase: 'fresh', nextDue: null }, 0, 5, 'Your first 5 characters', /Start practice/],
    ['brand new, other limit', { phase: 'fresh', nextDue: null }, 0, 12, 'Your first 12 characters', /Start practice/],
    ['reviews due', {}, 4, 0, '4 reviews', /Start practice/],
    ['reviews and new', {}, 1, 3, '1 review and 3 new', /Start practice/],
    ['done', { phase: 'resting', reviewedToday: 12, correctToday: 11 }, 0, 0, 'Done for today', null],
    ['nothing due', { phase: 'resting' }, 0, 0, 'Nothing to review today', null],
    ['all introduced', { phase: 'complete' }, 0, 0, 'Nothing to review today', null],
    ['all mastered', { phase: 'mastered' }, 0, 0, 'You know your kana', null],
  ]
  test.each(states)('%s', async (_, changes, due, fresh, heading, action) => {
    await open('/', { 'GET /api/dashboard': () => dashboard(changes, due, fresh) })
    await screen.findByRole('heading', { level: 1, name: heading })
    if (action) screen.getByRole('button', { name: action })
    else expect(screen.queryByRole('button', { name: /Start practice/ })).toBeNull()
  })

  test('explains when nothing can be loaded', async () => {
    vi.spyOn(console, 'error').mockImplementation(() => {})
    await open('/', {
      'GET /api/dashboard': () => {
        throw failure(500, 'internal', 'Something went wrong on the server.')
      },
    })
    expect((await screen.findByRole('alert')).textContent).toBe('Something went wrong on the server.')
  })

  test('uses the saved copy while offline', async () => {
    await open('/', { 'GET /api/queue': queue([card('hiragana', 'a'), newCard('hiragana', 'i')]) })
    await screen.findByRole('heading', { name: '3 reviews and 2 new' })
    await waitFor(() => expect(server.requests.filter((r) => r === 'GET /api/queue')).toHaveLength(4))
    router.go('/nowhere')
    server.offline = true
    await screen.findByText('There is nothing on this page')
    router.go('/')
    await screen.findByRole('heading', { name: '1 review and 1 new' })
    screen.getByText(/You are offline/)
    screen.getByText('Downloaded to this device.')
  })
})

describe('practice', () => {
  const start = async (cards: Card[], changes = {}) => {
    await open('/practice?mode=mixed', { 'GET /api/queue': queue(cards), 'GET /api/settings': () => ({ ...settings, ...changes }) })
    return cards
  }
  const input = () => screen.findByLabelText('Type the reading in romaji')

  test('a correct answer is confirmed and recorded', async () => {
    await start([card('hiragana', 'shi')])
    await user.type(await input(), 'si{Enter}') // an accepted alternative
    await screen.findByText('Correct')
    screen.getByText('shi') // the standard reading is shown
    await user.keyboard('{Enter}')
    await screen.findByRole('heading', { name: 'Not a single mistake' })
    await waitFor(() => expect(server.received).toMatchObject([{ cardId: 'hiragana:shi', answer: 'si', baseVersion: 4 }]))
    expect(server.received[0]).not.toHaveProperty('correct') // the server decides
  })

  test('a mistake shows the answer, the mix-up and comes back', async () => {
    await start([card('hiragana', 'nu')])
    await user.type(await input(), 'me{Enter}')
    await screen.findByText('Not quite.')
    screen.getByText('nu')
    screen.getByText('め')
    await user.keyboard('{Enter}')
    await user.type(await input(), 'nu{Enter}{Enter}')
    await screen.findByRole('heading', { name: 'Session finished' })
    screen.getByText('Worth another look')
    await waitFor(() => expect(server.received.map((e) => [e.answer, e.baseVersion])).toEqual([['me', 4], ['nu', 5]]))
  })

  test('"I don’t know" reveals the answer and counts as forgotten', async () => {
    await start([card('katakana', 'so')])
    await input()
    await user.keyboard('?')
    await screen.findByText('so', { selector: 'b' })
    await user.keyboard('{Enter}')
    await waitFor(() => expect(server.received).toMatchObject([{ answer: '' }]))
  })

  test('keeps what is being typed when a result arrives from the server', async () => {
    await start([card('hiragana', 'a'), card('hiragana', 'shi')])
    let reply = () => {}
    server.routes['POST /api/reviews'] = async ({ events }: { events: { id: string }[] }) => {
      await new Promise<void>((r) => (reply = r))
      return { results: events.map((e) => ({ id: e.id, outcome: 'applied', duplicate: false, correct: true, card: card('hiragana', 'a', { version: 5 }) })) }
    }
    await user.type(await input(), 'a{Enter}{Enter}')
    await screen.findByText('し')
    await user.type(await input(), 'sh')
    reply()
    await waitFor(() => expect(sync.pending).toBe(0))
    await user.type(await input(), 'i')
    expect(((await input()) as HTMLInputElement).value).toBe('shi')
  })

  test('a typing slip is not counted', async () => {
    await start([card('hiragana', 'ki')])
    await user.type(await input(), 'kj{Enter}')
    await screen.findByText(/“kj” is not a kana reading/)
    expect(server.received).toHaveLength(0)
  })

  test('the ease can be changed after a correct answer', async () => {
    await start([card('hiragana', 'ki')])
    await user.type(await input(), 'ki{Enter}')
    await user.click(await screen.findByRole('button', { name: /Hard/ }))
    await waitFor(() => expect(server.received).toMatchObject([{ answer: 'ki', ease: 'hard' }]))
  })

  test('continues by itself after a correct answer when asked to', async () => {
    await start([card('hiragana', 'ki')], { autoAdvance: true })
    await user.type(await input(), 'ki{Enter}')
    await screen.findByText('Correct')
    await screen.findByRole('heading', { name: 'Not a single mistake' }, { timeout: 2500 })
  })

  test('a new character is shown and heard before it is asked', async () => {
    await start([newCard('hiragana', 'ma')])
    await screen.findByText('New hiragana character')
    screen.getByText('ma')
    await waitFor(() => expect(playback.played).toEqual(['m'.charCodeAt(0)]))
    await user.keyboard('{Enter}')
    await input()
    expect(screen.queryByText('ma')).toBeNull()
  })

  test('listening plays the sound and hides the character', async () => {
    await start([card('listening', 'ne')])
    await input()
    await waitFor(() => expect(playback.played).toHaveLength(1))
    expect(document.body.textContent).not.toMatch(/[ねネ]/)
    await user.click(screen.getByRole('button', { name: 'Play the sound again' }))
    await waitFor(() => expect(playback.played).toHaveLength(2))
    await user.type(await input(), 'ne{Enter}')
    await screen.findByText('ねネ')
  })

  test('an unfinished session continues where it stopped', async () => {
    await start([card('hiragana', 'a'), card('hiragana', 'i')])
    await user.type(await input(), 'a{Enter}{Enter}')
    await screen.findByText('1 left')
    await user.keyboard('{Escape}')
    await user.click(await screen.findByRole('button', { name: /Continue practice/ }))
    await screen.findByText('1 left')
    screen.getByText('い')
  })

  test('works offline from downloaded cards', async () => {
    await open('/', { 'GET /api/queue': queue([card('hiragana', 'a')]) })
    await waitFor(() => expect(server.requests.filter((r) => r === 'GET /api/queue')).toHaveLength(4))
    server.offline = true
    await user.click(await screen.findByRole('button', { name: /Start practice/ }))
    await user.type(await input(), 'a{Enter}{Enter}')
    await screen.findByText(/1 answer saved on this device/)
    server.offline = false
    await app.ping()
    await waitFor(() => expect(server.received).toMatchObject([{ answer: 'a' }]))
  })

  test('says so when there is nothing to practise', async () => {
    await start([])
    await screen.findByRole('heading', { name: 'Nothing to practise here' })
  })
})

describe('chart', () => {
  const reference = (): Reference => ({
    generatedAt: '2026-12-18T04:00:00Z',
    curve,
    cards: TRACKS.flatMap((t) => characters.filter((c) => t !== 'listening' || c.id !== 'wo').map((c) => (c.id === 'nu' ? card(t, c.id, { slippery: true }) : newCard(t, c.id)))),
  })
  const routes = {
    'GET /api/kana': reference,
    'GET /api/kana/nu': () => ({
      cards: TRACKS.map((t) => card(t, 'nu')),
      curve,
      history: [{ cardId: 'hiragana:nu', reviewedAt: '2026-12-17T04:00:00Z', correct: false, rating: 'again', answer: 'me', answeredKana: 'me', responseMs: 1400, outcome: 'applied', scheduledDays: 0 }],
    }),
  }

  test('shows all 46 characters with their state in words', async () => {
    await open('/chart', routes)
    const sheet = await screen.findByRole('group', { name: 'Hiragana in gojūon order' })
    expect(within(sheet).getAllByRole('button')).toHaveLength(46)
    within(sheet).getByRole('button', { name: 'ぬ, nu. Needs review, often forgotten, estimated recall 85%' })
    within(sheet).getByRole('button', { name: 'あ, a. Not learned' })
  })

  test('switches script, and leaves を out of listening', async () => {
    await open('/chart', routes)
    await user.click(await screen.findByRole('radio', { name: 'Katakana' }))
    await screen.findByRole('button', { name: /^ヌ, nu/ })
    await user.click(screen.getByRole('radio', { name: 'Listening' }))
    const sheet = await screen.findByRole('group', { name: 'Listening in gojūon order' })
    expect(within(sheet).getAllByRole('button')).toHaveLength(45)
    within(sheet).getByText('same as お')
  })

  test('opens the details of a character and plays it', async () => {
    await open('/chart', routes)
    await user.click(await screen.findByRole('button', { name: /^ぬ/ }))
    const dialog = await screen.findByRole('dialog')
    await within(dialog).findByText(/Typed “me”/)
    within(dialog).getByText('3 of 4')
    within(dialog).getByRole('img', { name: /Estimated chance of remembering ぬ/ })
    expect(playback.played).toHaveLength(1)
  })
})

describe('statistics', () => {
  const stats = (introduced: number): Stats => ({
    generatedAt: '2026-12-18T04:00:00Z',
    days: 30,
    timezone: 'Asia/Taipei',
    observed: { reviews: introduced * 4, correct: introduced * 3, medianResponseMs: introduced ? 1900 : null, tracks: introduced ? { hiragana: { reviews: 4, correct: 3 } } : {} },
    activity: [{ date: '2026-12-17', reviews: 0, correct: 0 }, { date: '2026-12-18', reviews: introduced * 4, correct: introduced * 3 }],
    workload: [{ date: '2026-12-18', count: 1 }],
    confusions: introduced ? [{ track: 'hiragana', kanaId: 'nu', answeredKanaId: 'me', count: 2 }] : [],
    memory: { introduced, total: 137, strong: 0, averageRecall: introduced ? 0.85 : null, curve, cards: introduced ? [card('hiragana', 'nu')] : [] },
  })

  test('shows no numbers before there is data', async () => {
    await open('/statistics', { 'GET /api/stats': () => stats(0) })
    await screen.findByText(/There is nothing to measure yet/)
    expect(document.body.textContent).not.toContain('%')
  })

  test('keeps measured accuracy apart from the model’s estimate', async () => {
    await open('/statistics', { 'GET /api/stats': () => stats(1) })
    const measured = (await screen.findByRole('heading', { name: 'Answered right' })).parentElement!
    expect(measured.textContent).toMatch(/75%.*Measured\. 3 of 4 answers/s)
    const estimated = screen.getByRole('heading', { name: 'Likely to remember now' }).parentElement!
    expect(estimated.textContent).toMatch(/85%.*Estimated by the FSRS memory model/s)
    screen.getByText('2 times')
  })

  test('changes the period', async () => {
    const asked: string[] = []
    await open('/statistics', { 'GET /api/stats': (_: never, url: URL) => (asked.push(url.searchParams.get('days')!), stats(1)) })
    await user.click(await screen.findByRole('radio', { name: '90 days' }))
    await waitFor(() => expect(asked).toEqual(['30', '90']))
  })
})

describe('settings', () => {
  test('saves a change at once', async () => {
    let saved: unknown
    await open('/settings', { 'PATCH /api/settings': (b: object) => ((saved = b), { ...settings, ...b }) })
    const field = await screen.findByLabelText(/New characters per day/)
    await user.clear(field)
    await user.type(field, '8{Tab}')
    await waitFor(() => expect(saved).toEqual({ newPerDay: 8 }))
    await screen.findByText('Saved')
  })

  test('does not send a number that is out of range', async () => {
    await open('/settings')
    const field = (await screen.findByLabelText(/New characters per day/)) as HTMLInputElement
    await user.clear(field)
    await user.type(field, '900{Tab}')
    expect(field.value).toBe('5')
    expect(server.requests).not.toContain('PATCH /api/settings')
  })

  test('restores the old value when saving fails', async () => {
    await open('/settings')
    server.offline = true
    await user.click(await screen.findByRole('radio', { name: 'Gothic' }))
    await screen.findByText('Settings can only be changed while you are online.')
    expect((screen.getByRole('radio', { name: 'Textbook' }) as HTMLInputElement).checked).toBe(true)
  })

  test('warns before logging out would delete unsent answers', async () => {
    await open('/settings', {
      'POST /api/reviews': () => {
        throw failure(500, 'internal', 'broken')
      },
    })
    vi.spyOn(console, 'error').mockImplementation(() => {})
    await sync.add({ id: 'event-000000000001', cardId: 'hiragana:a', baseVersion: 0, answer: 'a', responseMs: null, reviewedAt: new Date().toISOString() }, false)
    await user.click(await screen.findByRole('button', { name: 'Log out' }))
    await screen.findByText(/1 answer could not be sent. Logging out deletes it for good/)
    expect(server.requests).not.toContain('POST /api/logout')
    await user.click(screen.getByRole('button', { name: 'Log out and delete' }))
    await screen.findByLabelText('Password')
    expect(sync.pending).toBe(0)
  })
})

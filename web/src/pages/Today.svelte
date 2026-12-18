<script lang="ts">
  import { onMount } from 'svelte'
  import ArrowRight from '@lucide/svelte/icons/arrow-right'
  import Volume2 from '@lucide/svelte/icons/volume-2'
  import Button from '../components/Button.svelte'
  import Columns from '../components/Columns.svelte'
  import Legend from '../components/Legend.svelte'
  import Segmented from '../components/Segmented.svelte'
  import Sheet from '../components/Sheet.svelte'
  import { api } from '../lib/api'
  import { app, cached, describe } from '../lib/app.svelte'
  import { audio } from '../lib/audio.svelte'
  import { calendarDate, dayPhrase, duration, plural, shortDate, weekday } from '../lib/format'
  import { character, glyph, trackNames } from '../lib/kana'
  import { savedSession } from '../lib/practice.svelte'
  import { router } from '../lib/router.svelte'
  import { downloadPacks, loadPack, sync } from '../lib/sync.svelte'
  import { MODES, TRACKS, type Card, type Dashboard, type Mode } from '../lib/types'

  let data = $state.raw<Dashboard>()
  let stale = $state(false)
  let error = $state('')
  let mode = $state<Mode>(app.settings!.defaultMode)
  let cards = $state.raw<Card[]>([])
  let resumable = $state<Mode>()

  const EXTRA = 5
  const modeNames: Record<Mode, string> = { mixed: 'Mixed', ...trackNames }

  onMount(load)

  async function load() {
    try {
      await sync.flush()
      await detectTimezone()
      ;({ value: data, stale } = await cached('dashboard', api.dashboard))
      resumable = (await savedSession())?.mode
      if (!stale) await downloadPacks().catch(() => undefined) // ready for going offline
      await showCards()
    } catch (e) {
      error = describe(e)
    }
  }

  // Before anything has been learned, the day boundary can safely follow the
  // device. Afterwards only the learner changes it, in the settings.
  async function detectTimezone() {
    const zone = Intl.DateTimeFormat().resolvedOptions().timeZone
    if (!zone || app.settings?.timezone !== 'Asia/Taipei' || zone === 'Asia/Taipei' || !app.online) return
    if ((await api.dashboard()).phase === 'fresh') await app.save({ timezone: zone }).catch(() => undefined)
  }

  async function showCards() {
    cards = (await loadPack(mode))?.cards ?? []
  }

  const plan = $derived(data?.plans[mode])
  // Offline, the downloaded cards are what is really available.
  const due = $derived(stale ? cards.filter((c) => c.state !== 'new').length : (plan?.due ?? 0))
  const fresh = $derived(stale ? cards.filter((c) => c.state === 'new').length : (plan?.new ?? 0))
  const ready = $derived(due + fresh > 0)
  const resume = $derived(resumable === mode)

  const headline = $derived.by(() => {
    if (!data) return ''
    if (data.phase === 'fresh' && fresh > 0) return `Your first ${fresh === 1 ? 'character' : plural(fresh, 'character')}`
    if (ready) {
      if (due && fresh) return `${plural(due, 'review')} and ${fresh} new`
      if (due) return plural(due, 'review')
      return plural(fresh, cards.every((c) => c.track === 'listening') ? 'new sound' : 'new character')
    }
    if (mode === 'listening' && data.tracks.listening.introduced === 0) return 'Listening starts tomorrow'
    if (data.phase === 'mastered') return 'You know your kana'
    return data.reviewedToday > 0 ? 'Done for today' : 'Nothing to review today'
  })

  const detail = $derived.by(() => {
    if (!data || !plan) return ''
    if (data.phase === 'fresh' && fresh > 0) return 'See each one, hear it, then recall it from memory.'
    if (ready) return stale ? 'Downloaded to this device.' : `This takes ${duration(plan.estimateSeconds)}.`
    if (mode === 'listening' && data.tracks.listening.introduced === 0) return 'A sound unlocks the day after you learn its character, so that you recall it rather than repeat it.'
    if (!data.nextDue) return ''
    const today = data.reviewedToday > 0 ? `${data.correctToday} of ${plural(data.reviewedToday, 'answer')} right today. ` : ''
    const next = `${today}Next: ${plural(data.nextDue.count, 'review')} ${dayPhrase(data.nextDue.date, data.date)}.`
    if (data.phase === 'mastered') return `Every character is holding for three weeks or longer. ${next}`
    if (data.phase === 'complete') return `You have met every character. ${next}`
    return next
  })

  function begin(extra = 0) {
    audio.unlock()
    router.go(`/practice?mode=${mode}${extra ? `&extra=${extra}` : ''}`)
  }

  function keydown(event: KeyboardEvent) {
    const target = event.target as HTMLElement
    if (event.key !== 'Enter' || event.repeat || target.closest('a, button, summary, select')) return
    if (ready || resume) begin()
  }

  const CELLS = 24
</script>

<svelte:window onkeydown={keydown} />

{#if error}
  <p class="gutter py-16 text-center text-ink-2" role="alert">{error}</p>
{:else if data && plan}
  <section class="hero on-field">
    <div class="copy">
      <p class="text-sm text-on-field-2">{calendarDate(data.date).toLocaleDateString('en', { weekday: 'long', month: 'long', day: 'numeric' })}</p>
      <h1 class="text-2xl">{headline}</h1>
      <p class="max-w-[36ch] text-on-field-2">{detail}</p>

      <div class="actions">
        {#if ready || resume}
          <Button kind="primary" onclick={() => begin()}>
            {resume ? 'Continue practice' : 'Start practice'}
            <ArrowRight size={20} aria-hidden="true" />
          </Button>
          <span class="hint text-sm text-on-field-2">or press Enter</span>
        {:else if plan.newBeyondLimit > 0 && !stale}
          <Button onclick={() => begin(EXTRA)}>Learn {Math.min(EXTRA, plan.newBeyondLimit)} more anyway</Button>
        {/if}
      </div>

      <div class="modes">
        <Segmented
          onField
          legend="What to practise"
          value={mode}
          options={MODES.map((m) => ({ value: m, label: modeNames[m], note: stale ? undefined : String(data!.plans[m].due + data!.plans[m].new) }))}
          onchange={(m) => {
            mode = m
            void showCards()
          }}
        />
      </div>
      {#if plan.newHeld > 0 && !stale}
        <p class="mt-4 text-sm text-on-field-2">{plural(plan.newHeld, 'new item')} held back until your backlog is smaller.</p>
      {/if}
    </div>

    <!-- The characters waiting in this session, written on today's sheet. -->
    <div class="paper" aria-hidden="true">
      {#each Array.from({ length: CELLS }, (_, i) => cards[i]) as card, i (i)}
        <span class="cell">
          {#if card?.track === 'listening'}
            <Volume2 strokeWidth={1.5} />
          {:else if card}
            <b lang="ja" class:traced={card.state === 'new'}>{glyph(character(card.kanaId), card.track)}</b>
          {/if}
        </span>
      {/each}
    </div>
  </section>

  <section class="gutter" aria-labelledby="progress">
    <div class="wrap-page">
      <div class="mt-12 mb-6 flex flex-wrap items-center justify-between gap-x-10 gap-y-4">
        <h2 id="progress" class="text-lg">What you know</h2>
        <Legend />
      </div>
      <div class="grid gap-x-10 gap-y-9 md:grid-cols-3">
        {#each TRACKS as track (track)}
          {@const info = data.tracks[track]}
          <a href="/chart?track={track}" class="track">
            <span class="flex items-baseline justify-between gap-3">
              <b class="font-semibold">{trackNames[track]}</b>
              <span class="tnum text-sm text-ink-2">{info.introduced} of {info.total} learned{info.strong ? `, ${info.strong} strong` : ''}</span>
            </span>
            <Sheet cells={info.cells} {track} />
          </a>
        {/each}
      </div>

      {#if data.upcoming.some((d) => d.count > 0)}
        <h2 class="mt-14 text-lg">The week ahead</h2>
        <p class="text-sm text-ink-2">Reviews already scheduled. New characters will add to this.</p>
        <div class="mt-9 max-w-2xl">
          <Columns
            title="Reviews per day, next seven days"
            unit="reviews"
            parts={[{ label: 'Scheduled', color: 'var(--blue)' }]}
            columns={data.upcoming.map((d, i) => ({ key: d.date, tick: i === 0 ? 'Today' : weekday(d.date), name: shortDate(d.date), values: [d.count] }))}
            totals
            table={false}
            height="7rem"
          />
        </div>
      {/if}
    </div>
  </section>
{/if}

<style>
  .hero {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    overflow: hidden;
    background: var(--field);
    color: var(--on-field);
  }
  .copy {
    padding-block: clamp(1.75rem, 5vw, 4rem);
    padding-left: max(clamp(1rem, 4.5vw, 4rem), (100vw - 76rem) / 2, env(safe-area-inset-left));
    padding-right: max(clamp(1rem, 4.5vw, 4rem), env(safe-area-inset-right));
  }
  h1 {
    margin-block: 0.35rem 0.75rem;
  }
  .actions {
    display: flex;
    align-items: center;
    gap: 1rem;
    min-height: 48px;
    margin-block: 1.5rem;
  }
  .modes {
    max-width: 30rem;
  }
  .paper {
    --cell: 5.25rem;
    display: grid;
    grid-auto-flow: column;
    grid-template-rows: repeat(1, var(--cell));
    grid-auto-columns: var(--cell);
    border-top: 1px solid rgb(255 255 255 / 0.3);
  }
  .cell {
    display: grid;
    place-items: center;
    border-right: 1px solid rgb(255 255 255 / 0.3);
    border-bottom: 1px solid rgb(255 255 255 / 0.3);
    background:
      linear-gradient(var(--field-line) 50%, #0000 0) center / 1px 8px repeat-y,
      linear-gradient(90deg, var(--field-line) 50%, #0000 0) center / 8px 1px repeat-x;
  }
  .cell b {
    font-family: var(--kana);
    font-weight: 400;
    font-size: calc(var(--cell) * 0.72);
    line-height: 1;
  }
  .traced {
    color: transparent;
    -webkit-text-stroke: 1.25px #fff;
  }
  .cell :global(svg) {
    width: 38%;
    height: 38%;
  }
  .track {
    display: grid;
    gap: 0.6rem;
    text-decoration: none;
  }
  .track:hover b {
    text-decoration: underline;
    text-underline-offset: 4px;
  }
  @media (hover: none) {
    .hint {
      display: none;
    }
  }
  @media (min-width: 52rem) {
    .hero {
      grid-template-columns: minmax(30rem, 1fr) minmax(0, 1fr);
    }
    .paper {
      --cell: clamp(7rem, 10.5vw, 9.5rem);
      grid-template-rows: repeat(3, minmax(var(--cell), 1fr));
      border-top: 0;
      border-left: 1px solid rgb(255 255 255 / 0.3);
    }
  }
</style>

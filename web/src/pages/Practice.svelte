<script lang="ts">
  import { onMount } from 'svelte'
  import ArrowRight from '@lucide/svelte/icons/arrow-right'
  import CloudOff from '@lucide/svelte/icons/cloud-off'
  import Volume2 from '@lucide/svelte/icons/volume-2'
  import X from '@lucide/svelte/icons/x'
  import Button from '../components/Button.svelte'
  import Square from '../components/Square.svelte'
  import { app, describe } from '../lib/app.svelte'
  import { audio } from '../lib/audio.svelte'
  import { duration, percent, plural } from '../lib/format'
  import { character, glyph, trackNames } from '../lib/kana'
  import { hanamaru, maru } from '../lib/marks'
  import { Practice } from '../lib/practice.svelte'
  import { router } from '../lib/router.svelte'
  import { summarize } from '../lib/session'
  import { sync } from '../lib/sync.svelte'
  import { MODES, type Ease, type Mode } from '../lib/types'

  const ADVANCE_MS = 1300

  const practice = new Practice()
  const requested = router.query.get('mode') as Mode
  const mode: Mode = MODES.includes(requested) ? requested : app.settings!.defaultMode
  const extra = Math.max(0, Math.min(46, Number(router.query.get('extra')) || 0))

  let text = $state('')
  let error = $state('')
  let input = $state<HTMLInputElement>()

  onMount(() => {
    practice.open(mode, extra).catch((e) => (error = describe(e)))
    // Phone keyboards cover the page in some browsers instead of resizing it.
    const viewport = window.visualViewport
    const fit = () => document.documentElement.style.setProperty('--visible', `${viewport!.height}px`)
    if (viewport) {
      fit()
      viewport.addEventListener('resize', fit)
    }
    return () => {
      viewport?.removeEventListener('resize', fit)
      practice.close()
    }
  })

  const card = $derived(practice.card)
  const c = $derived(practice.character)
  const listening = $derived(card?.track === 'listening')
  const kana = $derived(!card || !c ? '' : listening ? (practice.phase === 'ask' ? '' : c.hiragana + c.katakana) : glyph(c, card.track))
  const revealed = $derived(practice.phase === 'feedback' || practice.phase === 'intro')
  const total = $derived(practice.progress.done + practice.progress.left)

  $effect(() => {
    // Refocus and clear when a new question appears, and only then: results
    // from the server also update the session while the learner is typing.
    if (practice.turn > 0 && practice.phase === 'ask') {
      text = ''
      input?.focus({ preventScroll: true })
    }
  })

  $effect(() => {
    if (practice.phase !== 'feedback' || !practice.feedback?.correct || !app.settings?.autoAdvance) return
    const timer = setTimeout(() => practice.next(), ADVANCE_MS)
    return () => clearTimeout(timer)
  })

  function submit(event: SubmitEvent) {
    event.preventDefault()
    if (practice.phase === 'feedback') practice.next()
    else if (practice.phase === 'intro') practice.acknowledge()
    else practice.submit(text)
  }

  const grades: { ease: Ease; label: string; key: string }[] = [
    { ease: 'hard', label: 'Hard', key: '1' },
    { ease: 'good', label: 'Good', key: '2' },
    { ease: 'easy', label: 'Easy', key: '3' },
  ]

  function keydown(event: KeyboardEvent) {
    if (event.ctrlKey || event.metaKey || event.altKey || event.isComposing) return
    if (event.key === 'Escape') return leave()
    const onButton = (event.target as HTMLElement).closest('button, a')
    if (event.key === ' ' && !onButton && ['intro', 'ask', 'feedback'].includes(practice.phase)) {
      event.preventDefault() // no reading contains a space
      if (listening || practice.phase !== 'ask') void practice.replay()
    } else if (practice.phase === 'ask' && (event.key === '?' || event.key === '/')) {
      event.preventDefault()
      practice.unknown()
    } else if (practice.phase === 'feedback' && practice.feedback?.correct) {
      const grade = grades.find((g) => g.key === event.key)
      if (grade) {
        event.preventDefault()
        practice.next(grade.ease)
      }
    } else if (event.key === 'Enter' && !onButton && event.target !== input) {
      if (practice.phase === 'intro') practice.acknowledge()
      else if (practice.phase === 'feedback') practice.next()
      else if (practice.phase === 'done' || practice.phase === 'empty') leave()
    }
  }

  const leave = () => router.go('/')
  const summary = $derived(practice.phase === 'done' && practice.data ? summarize(practice.data) : undefined)
  const minutes = $derived(practice.data ? (Date.now() - practice.data.startedAt) / 1000 : 0)

  const spoken = $derived.by(() => {
    const f = practice.feedback
    if (!f || !c) return ''
    if (f.correct) return `Correct. ${c.romaji}.`
    return f.typed ? `Not quite. You typed ${f.typed}. The answer is ${c.romaji}.` : `The answer is ${c.romaji}.`
  })
</script>

<svelte:window onkeydown={keydown} />

<main class="screen">
  <header>
    <button type="button" class="icon" onclick={leave} aria-label="Leave practice. Your progress is saved."><X size={22} /></button>
    {#if total > 0 && practice.phase !== 'done'}
      <div class="progress" role="progressbar" aria-label="Session progress" aria-valuemin="0" aria-valuemax={total} aria-valuenow={practice.progress.done}>
        <i style:width="{(practice.progress.done / total) * 100}%"></i>
      </div>
      <span class="left tnum">{practice.progress.left} left</span>
    {/if}
    {#if !app.online}
      <span class="offline" title="Offline. Answers are saved on this device."><CloudOff size={18} aria-hidden="true" /><span class="sr-only">Offline. Answers are saved on this device.</span></span>
    {/if}
  </header>

  <p class="sr-only" aria-live="assertive">{spoken}</p>

  {#if error}
    <div class="message" role="alert">
      <h1 class="text-xl">Practice cannot start</h1>
      <p class="text-ink-2">{error}</p>
      <Button onclick={leave}>Back to today</Button>
    </div>
  {:else if practice.phase === 'empty'}
    <div class="message">
      <h1 class="text-xl">Nothing to practise here</h1>
      <p class="text-ink-2">
        {practice.downloaded ? 'You are offline and have finished every downloaded card.' : 'There are no due or new cards in this set today.'}
      </p>
      <Button onclick={leave}>Back to today</Button>
    </div>
  {:else if summary}
    <div class="message done">
      <svg viewBox={summary.missed.length ? '0 0 120 120' : '0 0 200 200'} class:flower={!summary.missed.length} aria-hidden="true">
        <path d={summary.missed.length ? maru : hanamaru} pathLength="1" />
      </svg>
      <h1 class="text-2xl">{summary.missed.length ? 'Session finished' : 'Not a single mistake'}</h1>
      <p class="text-ink-2">
        {plural(summary.cards, 'card')} in {duration(minutes)}{summary.introduced ? `, ${summary.introduced} of them new` : ''}.
        {#if summary.missed.length}{percent(summary.correct / summary.answers)} of your {summary.answers} answers were right.{/if}
      </p>
      {#if summary.missed.length}
        <div>
          <h2 class="mb-2 text-sm text-ink-2">Worth another look</h2>
          <ul class="missed">
            {#each summary.missed.slice(0, 8) as miss (miss.cardId)}
              {@const missed = practice.data!.cards[miss.cardId]!}
              {@const k = character(missed.kanaId)}
              <li>
                <button type="button" onclick={() => audio.play(k.sound, k.hiragana)} aria-label="Play {k.romaji}">
                  <span lang="ja">{glyph(k, missed.track)}</span>
                  <small>{k.romaji}</small>
                </button>
              </li>
            {/each}
          </ul>
        </div>
      {/if}
      {#if sync.pending > 0}
        <p class="text-sm text-ink-2">{plural(sync.pending, 'answer')} saved on this device, waiting for a connection.</p>
      {/if}
      <Button kind="primary" onclick={leave}>Back to today</Button>
    </div>
  {:else if card && c}
    <form onsubmit={submit}>
      <h1 class="what">
        {#if practice.phase === 'intro'}New {listening ? 'sound' : `${trackNames[card.track].toLowerCase()} character`}{:else}{trackNames[card.track]}{/if}
      </h1>

      <div class="stage">
        <Square
          {kana}
          reading={revealed ? c.romaji : ''}
          mark={practice.phase === 'feedback' ? (practice.feedback?.correct ? 'correct' : 'wrong') : undefined}
          label={kana ? `${trackNames[card.track]} character ${kana}` : undefined}
        >
          {#if listening && practice.phase === 'ask'}
            <button type="button" class="listen" class:playing={audio.playing} onpointerdown={(e) => e.preventDefault()} onclick={() => practice.replay()} aria-label="Play the sound again">
              <Volume2 strokeWidth={1.25} />
            </button>
          {/if}
        </Square>
      </div>

      <div class="under">
        {#if practice.phase === 'intro'}
          <p class="line">
            {#if !listening}Say it aloud.{/if}
            {#if c.accepts.length > 1}You can also type {c.accepts.slice(1).map((a) => `“${a}”`).join(' or ')}.{/if}
            {#if c.id === 'wo'}It sounds the same as お.{/if}
          </p>
        {:else if practice.phase === 'feedback' && practice.feedback}
          {@const f = practice.feedback}
          {#if f.correct}
            <p class="line"><b>Correct</b></p>
          {:else}
            <p class="line">
              {#if f.typed}
                <b>Not quite.</b> You typed “{f.typed}”{#if f.mistakenFor}, which is <span class="mini" lang="ja">{listening ? f.mistakenFor.hiragana : glyph(f.mistakenFor, card.track)}</span>{/if}
              {:else}
                This is <b>{c.romaji}</b>. It will come back in a moment.
              {/if}
            </p>
          {/if}
        {:else}
          <p class="line" role="status">
            {#if practice.typo}{practice.typo}
            {:else if audio.blocked && listening}Tap the speaker to hear the sound.{/if}
          </p>
        {/if}
        {#if audio.synthetic && audio.playing}<p class="line">Recording unavailable: this is your device’s synthetic voice.</p>{/if}

        <div class="entry" class:hidden={practice.phase === 'intro'}>
          <input
            bind:this={input}
            bind:value={text}
            aria-label="Type the reading in romaji"
            placeholder="romaji"
            type="text"
            inputmode="text"
            enterkeyhint={practice.phase === 'feedback' ? 'next' : 'go'}
            autocomplete="off"
            autocapitalize="none"
            autocorrect="off"
            spellcheck="false"
            maxlength="12"
            lang="en"
            class:locked={practice.phase === 'feedback'}
            onbeforeinput={(e) => practice.phase === 'feedback' && e.inputType !== 'insertLineBreak' && e.preventDefault()}
            oninput={() => (practice.typo = '')}
          />
        </div>

        <div class="buttons">
          {#if practice.phase === 'intro'}
            <Button keepFocus onclick={() => practice.replay()}><Volume2 size={20} aria-hidden="true" /> Hear again</Button>
            <Button kind="primary" type="submit">Got it <ArrowRight size={20} aria-hidden="true" /></Button>
          {:else if practice.phase === 'ask'}
            <Button keepFocus onclick={() => practice.unknown()}>I don’t know <kbd>?</kbd></Button>
            <Button keepFocus kind="primary" type="submit" disabled={!text.trim()}>Check</Button>
          {:else if practice.feedback?.correct}
            <div class="grades" role="group" aria-label="How hard was it?">
              {#each grades as g (g.ease)}
                <button type="button" onpointerdown={(e) => e.preventDefault()} onclick={() => practice.next(g.ease)}>{g.label} <kbd>{g.key}</kbd></button>
              {/each}
            </div>
          {:else}
            <Button keepFocus onclick={() => practice.replay()}><Volume2 size={20} aria-hidden="true" /> Hear again</Button>
            <Button keepFocus kind="primary" type="submit">Continue</Button>
          {/if}
        </div>
      </div>
    </form>
  {/if}
</main>

<style>
  .screen {
    height: var(--visible, 100dvh);
    min-height: 22rem;
    display: grid;
    grid-template-rows: auto minmax(0, 1fr);
    max-width: 46rem;
    margin-inline: auto;
    padding: max(0.5rem, env(safe-area-inset-top)) max(1rem, env(safe-area-inset-right)) max(1rem, env(safe-area-inset-bottom)) max(1rem, env(safe-area-inset-left));
  }
  header {
    display: flex;
    align-items: center;
    gap: 0.9rem;
    min-height: 48px;
  }
  .icon {
    display: grid;
    place-items: center;
    width: 44px;
    height: 44px;
    margin-left: -0.7rem;
    color: var(--ink-2);
  }
  .icon:hover {
    color: var(--ink);
  }
  .progress {
    flex: 1;
    height: 6px;
    background: var(--rule);
  }
  .progress i {
    display: block;
    height: 100%;
    background: var(--blue);
    transition: width 250ms ease-out;
  }
  .left {
    font-size: var(--text-sm);
    color: var(--ink-2);
  }
  .offline {
    color: var(--ink-2);
  }
  form {
    min-height: 0;
    display: grid;
    grid-template-rows: auto minmax(0, 1fr) auto;
    justify-items: center;
  }
  .what {
    padding-block: clamp(0rem, 2vh, 1.5rem) 0.75rem;
    font-size: var(--text-sm);
    font-weight: 500;
    color: var(--ink-2);
  }
  .stage {
    container-type: size;
    width: 100%;
    display: grid;
    place-items: center;
  }
  .listen {
    display: grid;
    place-items: center;
    width: 62%;
    aspect-ratio: 1;
    border-radius: 50%;
    background: var(--field);
    color: #fff;
    transition: background-color 120ms;
  }
  .listen:hover {
    background: var(--field-deep);
  }
  .listen :global(svg) {
    width: 46%;
    height: 46%;
  }
  .listen.playing {
    animation: sound 520ms ease-out;
  }
  @keyframes sound {
    from {
      box-shadow: 0 0 0 0 color-mix(in srgb, var(--blue) 55%, transparent);
    }
    to {
      box-shadow: 0 0 0 1.6rem transparent;
    }
  }
  .under {
    width: min(100%, 26rem);
    display: grid;
    gap: 0.6rem;
    padding-top: 0.75rem;
  }
  .line {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: center;
    gap: 0 0.3rem;
    min-height: 2.25rem;
    text-align: center;
    font-size: var(--text-sm);
    color: var(--ink-2);
  }
  .line b {
    color: var(--ink);
    font-weight: 600;
  }
  .mini {
    display: inline-grid;
    place-items: center;
    width: 2.1rem;
    height: 2.1rem;
    border: 1.5px solid var(--rule-strong);
    font-family: var(--kana);
    font-size: 1.5rem;
    line-height: 1;
    color: var(--ink);
  }
  .entry.hidden {
    display: none;
  }
  input {
    width: 100%;
    height: 3.5rem;
    border: 0;
    border-bottom: 2px solid var(--ink);
    border-radius: 0;
    background: none;
    font-family: var(--font-klee);
    font-size: 2rem;
    text-align: center;
  }
  input::placeholder {
    color: var(--ink-3);
    opacity: 0.6;
  }
  input:focus-visible {
    outline: 0;
    border-bottom-color: var(--blue);
    box-shadow: 0 1px 0 var(--blue);
  }
  input.locked {
    border-bottom-color: var(--rule-strong);
    box-shadow: none;
  }
  .buttons {
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: 1fr;
    gap: 0.6rem;
    padding-top: 0.35rem;
  }
  .grades {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    border: 1.5px solid var(--rule-strong);
    border-radius: var(--radius-sm);
  }
  .grades button {
    min-height: 45px;
    font-weight: 500;
    color: var(--ink-2);
  }
  .grades button + button {
    border-left: 1.5px solid var(--rule-strong);
  }
  .grades button:nth-child(2) {
    color: var(--ink);
    font-weight: 600;
    background: var(--panel);
  }
  .grades button:hover {
    color: var(--ink);
    background: var(--panel);
  }
  kbd {
    font: inherit;
    font-size: var(--text-xs);
    font-weight: 500;
    opacity: 0.7;
  }
  @media (hover: none) {
    kbd {
      display: none;
    }
  }
  .message {
    display: grid;
    align-content: center;
    justify-items: center;
    gap: 1rem;
    text-align: center;
    padding-block: 2rem;
    overflow-y: auto;
  }
  .message p {
    max-width: 40ch;
  }
  .done svg {
    width: 7rem;
    fill: none;
    stroke: var(--red);
    stroke-width: 7;
    stroke-linecap: round;
    stroke-linejoin: round;
    overflow: visible;
  }
  .done svg.flower {
    width: clamp(9rem, 30vh, 14rem);
    stroke-width: 6;
  }
  .done path {
    stroke-dasharray: 1;
    animation: draw 700ms ease-in-out;
  }
  .flower path {
    animation-duration: 1500ms;
  }
  @keyframes draw {
    from {
      stroke-dashoffset: 1;
    }
    to {
      stroke-dashoffset: 0;
    }
  }
  .missed {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    margin: 0;
    padding: 0 0 0 1.5px;
    list-style: none;
  }
  .missed button {
    display: grid;
    justify-items: center;
    width: 4rem;
    padding-block: 0.4rem 0.3rem;
    margin: 0 0 -1.5px -1.5px;
    border: 1.5px solid var(--rule-strong);
  }
  .missed button:hover {
    background: var(--panel);
  }
  .missed span {
    font-family: var(--kana);
    font-size: 2rem;
    line-height: 1.1;
  }
  .missed small {
    font-size: var(--text-xs);
    color: var(--ink-2);
  }
</style>

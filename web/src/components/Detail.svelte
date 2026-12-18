<script lang="ts">
  // Everything known about one character.
  import Volume2 from '@lucide/svelte/icons/volume-2'
  import { api, OfflineError } from '../lib/api'
  import { describe } from '../lib/app.svelte'
  import { audio } from '../lib/audio.svelte'
  import { ago, fullDate, percent, plural, seconds } from '../lib/format'
  import { character, glyph, trackNames } from '../lib/kana'
  import { batsu, maru } from '../lib/marks'
  import { statusText } from '../lib/status'
  import type { Card, CharacterDetail, Curve, Track } from '../lib/types'
  import ForgettingCurve from './ForgettingCurve.svelte'

  interface Props {
    id: string
    track: Track
    /** Cards already loaded for the chart, shown at once and when offline. */
    cards: Card[]
    curve: Curve
  }
  let { id, track, cards, curve }: Props = $props()

  const c = $derived(character(id))
  let detail = $state.raw<CharacterDetail>()
  let error = $state('')

  $effect(() => {
    const wanted = id
    detail = undefined
    error = ''
    api.character(wanted).then(
      (d) => wanted === id && (detail = d),
      (e) => wanted === id && (error = e instanceof OfflineError ? 'Connect to see past answers.' : describe(e)),
    )
  })

  const own = $derived(detail?.cards ?? cards.filter((k) => k.kanaId === id || (k.track === 'listening' && k.kanaId === c.sound)))
  const card = $derived(own.find((k) => k.track === track))
  const history = $derived(detail?.history.filter((h) => h.cardId === card?.id) ?? [])
</script>

<div class="detail">
  <div class="head">
    <div class="forms">
      <span lang="ja" class:main={track !== 'katakana'}>{c.hiragana}</span>
      <span lang="ja" class:main={track === 'katakana'}>{c.katakana}</span>
    </div>
    <div>
      <p class="romaji">{c.romaji}</p>
      {#if c.accepts.length > 1}<p class="text-xs text-ink-2">also {c.accepts.slice(1).join(', ')}</p>{/if}
    </div>
    <button type="button" class="play" onclick={() => audio.play(c.sound, c.hiragana)} aria-label="Play the pronunciation of {c.romaji}">
      <Volume2 size={24} aria-hidden="true" />
    </button>
  </div>
  {#if audio.synthetic && audio.playing}<p class="text-xs text-ink-2">Recording unavailable: this is your device’s synthetic voice.</p>{/if}
  {#if c.id === 'wo'}<p class="text-sm text-ink-2">を sounds the same as お, so the two share one recording and one listening card.</p>{/if}

  <table>
    <caption class="sr-only">Memory of {c.romaji} in each track</caption>
    <thead><tr><th scope="col"><span class="sr-only">Track</span></th><th scope="col">State</th><th scope="col">Recall now*</th></tr></thead>
    <tbody>
      {#each own as k (k.id)}
        <tr class:current={k.track === track}>
          <th scope="row">{trackNames[k.track]}</th>
          <td>{statusText(k)}</td>
          <td class="tnum">{k.recall === null ? '–' : percent(k.recall)}</td>
        </tr>
      {/each}
    </tbody>
  </table>
  <p class="foot">* Estimated by the FSRS memory model, not measured.</p>

  {#if card && card.recall !== null}
    <h2>{trackNames[track]} memory</h2>
    <dl>
      <div><dt>Last review</dt><dd title={fullDate(card.lastReviewAt!)}>{ago(card.lastReviewAt!)}</dd></div>
      <div><dt>Next review</dt><dd title={fullDate(card.dueAt!)}>{new Date(card.dueAt!).getTime() <= Date.now() ? 'now' : ago(card.dueAt!)}</dd></div>
      <div><dt>Answered right</dt><dd class="tnum">{card.successes} of {card.reviews}</dd></div>
      <div><dt>Forgotten</dt><dd class="tnum">{plural(card.lapses, 'time')}</dd></div>
    </dl>
    <ForgettingCurve {card} {curve} name={glyph(c, track)} height={190} />
  {:else if card}
    <p class="text-sm text-ink-2">You have not learned this {track === 'listening' ? 'sound' : 'character'} in {trackNames[track].toLowerCase()} yet.</p>
  {/if}

  {#if history.length > 0}
    <h2>Past answers</h2>
    <ol>
      {#each history.slice(0, 12) as h (h.reviewedAt + h.outcome)}
        <li>
          <svg class="sign" viewBox={h.correct ? '0 0 120 120' : '0 0 60 60'} aria-hidden="true"><path d={h.correct ? maru : batsu} stroke-width={h.correct ? 13 : 7} /></svg>
          <span>
            {#if h.correct}Right{h.rating === 'good' ? '' : `, ${h.rating}`}{:else if h.answer}Typed “{h.answer}”{:else}Did not know{/if}
            {#if h.outcome === 'superseded'}<span class="text-ink-2">(not scheduled)</span>{/if}
          </span>
          <span class="tnum text-ink-2">{h.responseMs === null ? '' : seconds(h.responseMs)}</span>
          <time class="text-ink-2" datetime={h.reviewedAt} title={fullDate(h.reviewedAt)}>{ago(h.reviewedAt)}</time>
        </li>
      {/each}
    </ol>
  {:else if error}
    <p class="text-sm text-ink-2">{error}</p>
  {/if}
</div>

<style>
  .detail {
    display: grid;
    gap: 1rem;
    min-width: 0;
  }
  .head {
    display: flex;
    align-items: center;
    gap: 1rem;
  }
  .forms {
    display: flex;
  }
  .forms span {
    display: grid;
    place-items: center;
    width: 4.25rem;
    height: 4.25rem;
    border: 1.5px solid var(--rule-strong);
    font-family: var(--kana);
    font-size: 2.75rem;
    line-height: 1;
    color: var(--ink-3);
  }
  .forms span + span {
    border-left: 0;
  }
  .forms .main {
    color: var(--ink);
  }
  .romaji {
    font-family: var(--font-klee);
    font-size: 1.75rem;
    line-height: 1.1;
  }
  .play {
    display: grid;
    place-items: center;
    width: 3.25rem;
    height: 3.25rem;
    margin-left: auto;
    border-radius: 50%;
    background: var(--field);
    color: #fff;
  }
  .play:hover {
    background: var(--field-deep);
  }
  .foot {
    margin-top: -0.5rem;
    font-size: var(--text-xs);
    color: var(--ink-3);
  }
  h2 {
    margin-top: 0.5rem;
    font-size: var(--text-base);
  }
  table {
    width: 100%;
    border-collapse: collapse;
    font-size: var(--text-sm);
  }
  th,
  td {
    padding: 0.45rem 0.5rem 0.45rem 0;
    border-bottom: 1px solid var(--rule);
    text-align: left;
    font-weight: 400;
  }
  thead th {
    padding-top: 0;
    font-size: var(--text-xs);
    color: var(--ink-3);
  }
  th:last-child,
  td:last-child {
    padding-right: 0;
    text-align: right;
  }
  .current th,
  .current td {
    font-weight: 600;
  }
  dl {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0.75rem 1rem;
    margin: 0;
  }
  dt {
    font-size: var(--text-xs);
    color: var(--ink-3);
  }
  dd {
    margin: 0;
    font-size: var(--text-sm);
    font-weight: 500;
  }
  ol {
    margin: 0;
    padding: 0;
    list-style: none;
    font-size: var(--text-sm);
  }
  li {
    display: grid;
    grid-template-columns: 1.25rem 1fr auto 6.5rem;
    gap: 0.5rem;
    padding-block: 0.35rem;
    border-bottom: 1px solid var(--rule);
  }
  .sign {
    width: 0.85rem;
    align-self: center;
    fill: none;
    stroke: var(--red);
    stroke-linecap: round;
  }
  li time {
    text-align: right;
  }
</style>

<script lang="ts">
  import { onMount } from 'svelte'
  import Button from '../components/Button.svelte'
  import Columns from '../components/Columns.svelte'
  import ForgettingCurve from '../components/ForgettingCurve.svelte'
  import Segmented from '../components/Segmented.svelte'
  import { api } from '../lib/api'
  import { cached, describe } from '../lib/app.svelte'
  import { ago, percent, plural, seconds, shortDate } from '../lib/format'
  import { character, glyph, trackNames } from '../lib/kana'
  import { sync } from '../lib/sync.svelte'
  import { TRACKS, type Card, type Stats } from '../lib/types'

  let days = $state('30')
  let data = $state.raw<Stats>()
  let stale = $state(false)
  let loading = $state(false)
  let error = $state('')
  let chosen = $state<string>()

  onMount(async () => {
    await sync.flush()
    await load()
  })

  async function load() {
    loading = true
    error = ''
    const wanted = days
    try {
      const result = await cached(`stats:${wanted}`, () => api.stats(Number(wanted)))
      if (wanted !== days) return
      data = result.value
      stale = result.stale
    } catch (e) {
      data = undefined
      error = describe(e)
    } finally {
      loading = false
    }
  }

  const o = $derived(data?.observed)
  const m = $derived(data?.memory)
  // Weakest first: these are the curves worth looking at.
  const weakest = $derived([...(m?.cards ?? [])].sort((a, b) => a.stability - b.stability))
  const card = $derived(weakest.find((c) => c.id === chosen) ?? weakest[0])
  const label = (c: Card) => glyph(character(c.kanaId), c.track)
  const tickEvery = $derived(days === '7' ? 1 : days === '30' ? 7 : 21)
</script>

<div class="gutter">
  <div class="wrap-page">
    <div class="top">
      <h1 class="text-xl">Statistics</h1>
      <Segmented
        legend="Period"
        value={days}
        options={[
          { value: '7', label: '7 days' },
          { value: '30', label: '30 days' },
          { value: '90', label: '90 days' },
        ]}
        onchange={(d) => {
          days = d
          void load()
        }}
      />
    </div>

    {#if error}
      <p class="py-16 text-center text-ink-2" role="alert">{error}</p>
    {:else if data && o && m}
      {#if stale}<p class="mb-4 text-sm text-ink-2">Saved on this device {ago(data.generatedAt)}.</p>{/if}
      {#if m.introduced === 0}
        <div class="grid justify-items-start gap-4 py-12">
          <p class="max-w-[44ch] text-lg">There is nothing to measure yet. After your first session, this page shows how your memory is doing.</p>
          <Button kind="primary" href="/">Go to today</Button>
        </div>
      {:else}
        <div class="body" class:loading>
          <section class="figures" aria-label="Summary">
            <div>
              <h2>Answered right</h2>
              <p class="big">{o.reviews ? percent(o.correct / o.reviews) : '–'}</p>
              <p class="note"><b>Measured.</b> {o.reviews ? `${o.correct} of ${plural(o.reviews, 'answer')} in the last ${data.days} days.` : `No answers in the last ${data.days} days.`}</p>
            </div>
            <div>
              <h2>Likely to remember now</h2>
              <p class="big">{m.averageRecall === null ? '–' : percent(m.averageRecall)}</p>
              <p class="note"><b>Estimated</b> by the FSRS memory model, averaged over {plural(m.introduced, 'learned card')}.</p>
            </div>
            <div>
              <h2>Well retained</h2>
              <p class="big">{m.strong}</p>
              <p class="note">of {m.total} cards. Expected to last three weeks or more.</p>
            </div>
            <div>
              <h2>Typical answer time</h2>
              <p class="big">{o.medianResponseMs === null ? '–' : seconds(o.medianResponseMs)}</p>
              <p class="note">Median. Never affects your schedule.</p>
            </div>
          </section>

          <section aria-labelledby="curve">
            <h2 id="curve" class="text-lg">How a memory fades</h2>
            <p class="lead">The model’s forgetting curve for one card, with your other cards behind it. Weakest memories come first.</p>
            <div class="picker" role="group" aria-label="Card">
              {#each weakest as w (w.id)}
                <button type="button" class:on={w.id === card?.id} aria-pressed={w.id === card?.id} aria-label="{label(w)} {w.track === 'listening' ? 'listen' : 'read'}, {trackNames[w.track]} {character(w.kanaId).romaji}" onclick={() => (chosen = w.id)}>
                  <span lang="ja">{label(w)}</span>
                  <small>{w.track === 'listening' ? 'listen' : 'read'}</small>
                </button>
              {/each}
            </div>
            {#if card}
              <ForgettingCurve {card} others={weakest.filter((w) => w.id !== card.id)} curve={m.curve} name="{label(card)}, {trackNames[card.track].toLowerCase()}" height={280} />
            {/if}
          </section>

          <div class="pair">
            <section aria-labelledby="activity">
              <h2 id="activity" class="text-lg">Your answers</h2>
              <p class="lead">Every answer you gave, by day.</p>
              <Columns
                title="Answers per day"
                unit="answers"
                parts={[{ label: 'Right', color: 'var(--blue)' }, { label: 'Wrong', color: 'var(--red)' }]}
                columns={data.activity.map((d, i) => ({
                  key: d.date,
                  tick: (data!.activity.length - 1 - i) % tickEvery === 0 ? shortDate(d.date) : '',
                  name: shortDate(d.date),
                  values: [d.correct, d.reviews - d.correct],
                }))}
              />
            </section>
            <section aria-labelledby="workload">
              <h2 id="workload" class="text-lg">Coming up</h2>
              <p class="lead">Reviews already scheduled for the next two weeks. Overdue cards count as today.</p>
              <div class="pt-4 md:pt-[1.26rem]">
                <Columns
                  title="Scheduled reviews per day"
                  unit="reviews"
                  parts={[{ label: 'Scheduled', color: 'var(--blue)' }]}
                  columns={data.workload.map((d, i) => ({ key: d.date, tick: i === 0 ? 'Today' : i % 4 === 0 ? shortDate(d.date) : '', name: shortDate(d.date), values: [d.count] }))}
                  totals
                />
              </div>
            </section>
          </div>

          <div class="pair">
            <section aria-labelledby="confused">
              <h2 id="confused" class="text-lg">Mixed up most often</h2>
              {#if data.confusions.length === 0}
                <p class="lead">No mix-ups in this period.</p>
              {:else}
                <p class="lead">What you saw or heard, and what you typed instead.</p>
                <ul class="mixups">
                  {#each data.confusions as x (x.track + x.kanaId + x.answeredKanaId)}
                    {@const a = character(x.kanaId)}
                    {@const b = character(x.answeredKanaId)}
                    <li>
                      <span class="kana" lang="ja">{glyph(a, x.track)}</span>
                      <span>{a.romaji}</span>
                      <span class="text-ink-3">as</span>
                      <span class="kana" lang="ja">{glyph(b, x.track)}</span>
                      <span>{b.romaji}</span>
                      <span class="count tnum">{plural(x.count, 'time')}{x.track === 'listening' ? ', by ear' : ''}</span>
                    </li>
                  {/each}
                </ul>
              {/if}
            </section>
            <section aria-labelledby="bytrack">
              <h2 id="bytrack" class="text-lg">By track</h2>
              <p class="lead">Measured over the last {data.days} days.</p>
              <table>
                <thead><tr><th scope="col">Track</th><th scope="col">Answers</th><th scope="col">Right</th></tr></thead>
                <tbody>
                  {#each TRACKS as t (t)}
                    {@const r = o.tracks[t]}
                    <tr><th scope="row">{trackNames[t]}</th><td class="tnum">{r?.reviews ?? 0}</td><td class="tnum">{r?.reviews ? percent(r.correct / r.reviews) : '–'}</td></tr>
                  {/each}
                </tbody>
              </table>
            </section>
          </div>
        </div>
      {/if}
    {/if}
  </div>
</div>

<style>
  .top {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 1rem 2rem;
    padding-block: 1.5rem;
  }
  .body {
    display: grid;
    gap: 3.5rem;
    transition: opacity 150ms;
  }
  .body.loading {
    opacity: 0.55;
  }
  section {
    min-width: 0;
  }
  .lead {
    margin: 0.2rem 0 1rem;
    max-width: 60ch;
    font-size: var(--text-sm);
    color: var(--ink-2);
  }
  .figures {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    border: 1.5px solid var(--rule);
  }
  .figures > div {
    padding: 1.1rem 1.25rem 1.25rem;
    border: 0 solid var(--rule);
  }
  .figures > div:nth-child(even) {
    border-left-width: 1.5px;
  }
  .figures > div:nth-child(n + 3) {
    border-top-width: 1.5px;
  }
  .figures h2 {
    font-size: var(--text-sm);
    font-weight: 500;
    letter-spacing: 0;
  }
  .big {
    font-size: clamp(2.25rem, 1.6rem + 2.2vw, 3.25rem);
    font-weight: 600;
    line-height: 1.15;
    letter-spacing: -0.03em;
  }
  .note {
    font-size: var(--text-xs);
    color: var(--ink-2);
  }
  .picker {
    display: flex;
    overflow-x: auto;
    padding: 2px 2px 0.75rem;
    margin-bottom: 0.5rem;
  }
  .picker button {
    flex: none;
    display: grid;
    justify-items: center;
    align-content: center;
    width: 3.1rem;
    height: 3.6rem;
    margin-right: -1.5px;
    border: 1.5px solid var(--rule);
  }
  .picker button:hover {
    background: var(--panel);
  }
  .picker button.on {
    z-index: 1;
    border-color: var(--field);
    background: var(--field);
    color: #fff;
  }
  .picker span {
    font-family: var(--kana);
    font-size: 1.6rem;
    line-height: 1.1;
  }
  .picker small {
    font-size: var(--text-xs);
    line-height: 1.2;
    color: var(--ink-3);
  }
  .picker .on small {
    color: var(--on-field-2);
  }
  .pair {
    display: grid;
    gap: 3.5rem;
  }
  .mixups {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .mixups li {
    display: grid;
    grid-template-columns: 2.4rem 2.2rem 1.6rem 2.4rem 2.2rem 1fr;
    align-items: center;
    gap: 0.5rem;
    padding-block: 0.4rem;
    border-bottom: 1px solid var(--rule);
    font-size: var(--text-sm);
  }
  .mixups .kana {
    display: grid;
    place-items: center;
    width: 2.4rem;
    height: 2.4rem;
    border: 1.5px solid var(--rule-strong);
    font-family: var(--kana);
    font-size: 1.6rem;
    line-height: 1;
  }
  .mixups .count {
    text-align: right;
    color: var(--ink-2);
  }
  table {
    width: 100%;
    border-collapse: collapse;
    font-size: var(--text-sm);
  }
  th,
  td {
    padding-block: 0.65rem;
    border-bottom: 1px solid var(--rule);
    text-align: left;
    font-weight: 400;
  }
  thead th {
    padding-top: 0;
    color: var(--ink-3);
    font-size: var(--text-xs);
  }
  th + th,
  td {
    text-align: right;
  }
  @media (min-width: 52rem) {
    .figures {
      grid-template-columns: repeat(4, minmax(0, 1fr));
    }
    .figures > div:nth-child(n + 3) {
      border-top-width: 0;
    }
    .figures > div:nth-child(n + 2) {
      border-left-width: 1.5px;
    }
    .pair {
      grid-template-columns: 1fr 1fr;
      gap: 3.5rem;
    }
  }
</style>

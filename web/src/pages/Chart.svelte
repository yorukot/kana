<script lang="ts">
  import { onMount } from 'svelte'
  import X from '@lucide/svelte/icons/x'
  import Detail from '../components/Detail.svelte'
  import Legend from '../components/Legend.svelte'
  import Segmented from '../components/Segmented.svelte'
  import Tile from '../components/Tile.svelte'
  import { api } from '../lib/api'
  import { cached, describe } from '../lib/app.svelte'
  import { audio } from '../lib/audio.svelte'
  import { ago, percent } from '../lib/format'
  import { character, characters, glyph, rows, trackNames } from '../lib/kana'
  import { router } from '../lib/router.svelte'
  import { statusText } from '../lib/status'
  import { sync } from '../lib/sync.svelte'
  import { TRACKS, type Card, type Reference, type Track } from '../lib/types'

  const asked = router.query.get('track') as Track
  let track = $state<Track>(TRACKS.includes(asked) ? asked : 'hiragana')
  // Beside the chart there is room for one character from the start.
  let selected = $state<string | undefined>(matchMedia('(min-width: 68rem)').matches ? 'a' : undefined)
  let readings = $state(true)
  let data = $state.raw<Reference>()
  let savedAt = $state('')
  let error = $state('')
  let wide = $state(matchMedia('(min-width: 68rem)').matches)
  let dialog = $state<HTMLDialogElement>()

  onMount(() => {
    void load()
    const query = matchMedia('(min-width: 68rem)')
    const change = () => (wide = query.matches)
    query.addEventListener('change', change)
    return () => query.removeEventListener('change', change)
  })

  async function load() {
    try {
      await sync.flush()
      const { value, stale } = await cached('reference', api.reference)
      data = value
      savedAt = stale ? value.generatedAt : ''
    } catch (e) {
      error = describe(e)
    }
  }

  const byKana = $derived(new Map((data?.cards ?? []).filter((c) => c.track === track).map((c) => [c.kanaId, c])))
  const counts = $derived.by(() => {
    const n = { new: 0, fresh: 0, due: 0, strong: 0, slippery: 0 }
    for (const c of byKana.values()) {
      n[c.status]++
      if (c.slippery) n.slippery++
    }
    return n
  })

  function name(card: Card) {
    const c = character(card.kanaId)
    const recall = card.recall === null ? '' : `, estimated recall ${percent(card.recall)}`
    return `${glyph(c, track)}, ${c.romaji}. ${statusText(card)}${recall}`
  }

  function open(id: string) {
    selected = id
    const c = character(id)
    void audio.play(c.sound, c.hiragana)
    if (!wide) dialog?.showModal()
  }

  // Arrow keys walk the sheet the way it is drawn: transposed on wide screens.
  function keydown(event: KeyboardEvent, id: string) {
    const transposed = matchMedia('(min-width: 52rem)').matches
    const vertical = { ArrowUp: -1, ArrowDown: 1 }[event.key]
    const horizontal = { ArrowLeft: -1, ArrowRight: 1 }[event.key]
    const dc = transposed ? vertical : horizontal
    const dr = transposed ? horizontal : vertical
    const c = character(id)
    if (!dc && !dr) return
    event.preventDefault()
    let row = rows.indexOf(c.row)
    let column = c.column
    for (let i = 0; i < 11; i++) {
      row += dr ?? 0
      column += dc ?? 0
      const next = characters.find((k) => k.row === rows[row] && k.column === column && byKana.has(k.id))
      if (next) return document.getElementById(`tile-${next.id}`)?.focus()
    }
  }
</script>

<div class="gutter">
  <div class="wrap-page">
    <div class="top">
      <h1 class="text-xl">Kana chart</h1>
      <div class="tools">
        <Segmented
          legend="Script"
          value={track}
          options={TRACKS.map((t) => ({ value: t, label: trackNames[t] }))}
          onchange={(t) => {
            track = t
            router.go(`/chart?track=${t}`, true)
          }}
        />
        <label class="check"><input type="checkbox" bind:checked={readings} /> Show readings</label>
      </div>
    </div>

    {#if error}
      <p class="py-16 text-center text-ink-2" role="alert">{error}</p>
    {:else if data}
      {#if savedAt}<p class="mb-4 text-sm text-ink-2">Saved on this device {ago(savedAt)}.</p>{/if}
      <div class="layout">
        <div>
          <div class="sheet" role="group" aria-label="{trackNames[track]} in gojūon order">
            {#each characters as c (c.id)}
              {@const card = byKana.get(c.id)}
              {#if card}
                <button
                  type="button"
                  id="tile-{c.id}"
                  class="cell"
                  class:selected={wide && selected === c.id}
                  style:--row={rows.indexOf(c.row) + 1}
                  style:--column={c.column + 1}
                  aria-label={name(card)}
                  aria-pressed={wide ? selected === c.id : undefined}
                  onclick={() => open(c.id)}
                  onkeydown={(e) => keydown(e, c.id)}
                >
                  <span class="square"><Tile kana={glyph(c, track)} status={card.status} recall={card.recall} slippery={card.slippery} /></span>
                  {#if readings}<small>{c.romaji}</small>{/if}
                </button>
              {:else}
                <!-- を has no sound of its own in the listening track. -->
                <span class="cell none" style:--row={rows.indexOf(c.row) + 1} style:--column={c.column + 1}><span>same as お</span></span>
              {/if}
            {/each}
          </div>

          <div class="mt-6"><Legend {counts} /></div>
          <p class="mt-3 max-w-[62ch] text-sm text-ink-2">Ink fades as the estimated chance of remembering a character falls.</p>
        </div>

        {#if wide}
          <aside aria-label="Selected character">
            <Detail id={selected ?? 'a'} {track} cards={data.cards} curve={data.curve} />
          </aside>
        {/if}
      </div>

      <dialog
        bind:this={dialog}
        aria-label={selected ? `Details for ${character(selected).romaji}` : 'Details'}
        onclick={(e) => e.target === dialog && dialog?.close()}
        onclose={() => (selected = wide ? selected : undefined)}
      >
        {#if selected && !wide}
          <div class="panel">
            <button type="button" class="close" aria-label="Close" onclick={() => dialog?.close()}><X size={22} /></button>
            <Detail id={selected} {track} cards={data.cards} curve={data.curve} />
          </div>
        {/if}
      </dialog>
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
  .tools {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.75rem 1.5rem;
  }
  .check {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    min-height: 44px;
    font-size: var(--text-sm);
    cursor: pointer;
  }
  .check input {
    width: 24px;
    height: 24px;
    accent-color: var(--blue);
  }
  .layout {
    display: grid;
    gap: 2.5rem;
  }
  .sheet {
    display: grid;
    grid-template-columns: repeat(5, minmax(0, 1fr));
    gap: 1.5px;
    max-width: 30rem;
    margin-inline: auto;
    padding: 1.5px;
  }
  /* A square for the character and, under it, a strip for its reading. */
  .cell {
    position: relative;
    grid-row: var(--row);
    grid-column: var(--column);
    display: flex;
    flex-direction: column;
    outline: 1.5px solid var(--rule);
    background: var(--paper);
    transition: background-color 100ms;
  }
  .square {
    width: 100%;
    aspect-ratio: 1;
  }
  button.cell:hover {
    background: var(--panel);
  }
  button.cell:focus-visible,
  .cell.selected {
    z-index: 1;
    outline: 2.5px solid var(--blue);
  }
  .cell small {
    width: 100%;
    padding-bottom: 0.35rem;
    font-size: var(--text-sm);
    line-height: 1.1;
    text-align: center;
    color: var(--ink-2);
  }
  .none {
    align-items: center;
    justify-content: center;
    padding: 0.25rem;
    text-align: center;
    font-size: var(--text-xs);
    line-height: 1.2;
    color: var(--ink-3);
  }
  aside {
    min-width: 0;
  }
  dialog {
    width: 100%;
    max-width: 34rem;
    max-height: 88dvh;
    margin: auto auto 0;
    padding: 0;
    border: 0;
    border-radius: 12px 12px 0 0;
    background: var(--paper);
    color: var(--ink);
    overflow-y: auto;
  }
  dialog[open] {
    animation: rise 200ms ease-out;
  }
  dialog::backdrop {
    background: rgb(8 12 24 / 0.5);
  }
  .panel {
    padding: 3.25rem 1.25rem max(1.5rem, env(safe-area-inset-bottom));
  }
  .close {
    position: absolute;
    top: 0.4rem;
    right: 0.5rem;
    display: grid;
    place-items: center;
    width: 44px;
    height: 44px;
  }
  @keyframes rise {
    from {
      transform: translateY(2rem);
      opacity: 0;
    }
  }
  /* Landscape: turn the table on its side, like the poster in a classroom. */
  @media (min-width: 52rem) {
    .sheet {
      grid-template-columns: repeat(11, minmax(0, 1fr));
      max-width: none;
    }
    .cell {
      grid-row: var(--column);
      grid-column: var(--row);
    }
  }
  @media (min-width: 68rem) {
    .layout {
      grid-template-columns: minmax(0, 1fr) 21rem;
      gap: 3rem;
    }
  }
</style>

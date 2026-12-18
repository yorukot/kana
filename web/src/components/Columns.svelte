<script lang="ts">
  // A column chart with one or two stacked parts. Hover, tap or use the arrow
  // keys to read a column; the same numbers are in the table underneath.
  interface Column {
    key: string
    /** Axis label. Columns without one get no tick. */
    tick: string
    /** Full name used in the tooltip and table. */
    name: string
    values: number[]
  }
  interface Props {
    title: string
    unit: string
    parts: { label: string; color: string }[]
    columns: Column[]
    /** Print each total above its column. Only for few columns. */
    totals?: boolean
    height?: string
    table?: boolean
  }
  let { title, unit, parts, columns, totals = false, height = '9rem', table = true }: Props = $props()

  const sum = (c: Column) => c.values.reduce((a, b) => a + b, 0)
  const highest = $derived(Math.max(...columns.map(sum), 1))
  // Round the axis up to a clean number, with at least a few units of room.
  const top = $derived.by(() => {
    const raw = Math.max(highest, 4)
    const magnitude = 10 ** Math.floor(Math.log10(raw))
    return [1, 2, 4, 5, 10].map((m) => m * magnitude).find((m) => m >= raw)!
  })

  let active = $state<number>()
  const shown = $derived(active === undefined ? undefined : columns[active])

  function keydown(event: KeyboardEvent) {
    const step = { ArrowLeft: -1, ArrowRight: 1 }[event.key]
    if (!step) return
    event.preventDefault()
    active = Math.min(columns.length - 1, Math.max(0, (active ?? (step > 0 ? -1 : columns.length)) + step))
  }
</script>

<figure>
  {#if parts.length > 1}
    <ul class="legend">
      {#each parts as part (part.label)}<li><i style:background={part.color}></i>{part.label}</li>{/each}
    </ul>
  {/if}
  <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
  <div
    class="plot"
    style:height
    role="group"
    aria-label="{title}. Use the arrow keys to read each day."
    tabindex="0"
    onkeydown={keydown}
    onblur={() => (active = undefined)}
    onpointerleave={() => (active = undefined)}
  >
    {#if !totals}
      <span class="line" style:bottom="100%"><b class="tnum">{top}</b></span>
      <span class="line" style:bottom="50%"><b class="tnum">{top / 2}</b></span>
    {/if}
    <div class="columns" class:indent={!totals}>
      {#each columns as column, i (column.key)}
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div class="column" class:active={i === active} onpointerenter={() => (active = i)} onpointerdown={() => (active = i)}>
          <div class="stack" style:height="{(sum(column) / top) * 100}%">
            {#if totals && sum(column) > 0}<b class="total tnum">{sum(column)}</b>{/if}
            {#each column.values as value, p (p)}
              {#if value > 0}<i style:flex-grow={value} style:background={parts[p]!.color}></i>{/if}
            {/each}
          </div>
        </div>
      {/each}
    </div>
    {#if shown && !(totals && parts.length === 1)}
      <div class="tip" class:flip={active! > columns.length / 2} style:--x={(active! + 0.5) / columns.length} aria-live="polite">
        <span>{shown.name}</span>
        {#each parts as part, p (part.label)}
          <span class="row"><i style:background={part.color}></i><b class="tnum">{shown.values[p]}</b> {part.label.toLowerCase()}</span>
        {/each}
      </div>
    {/if}
  </div>
  <div class="ticks" class:indent={!totals} class:many={columns.length > 10} aria-hidden="true">
    {#each columns as column (column.key)}<span>{column.tick}</span>{/each}
  </div>
  {#if table}
    <details>
      <summary>Show as a table</summary>
      <div class="scroll">
        <table>
          <thead><tr><th scope="col">Day</th>{#each parts as part (part.label)}<th scope="col">{part.label} {unit}</th>{/each}</tr></thead>
          <tbody>
            {#each columns as column (column.key)}
              <tr><th scope="row">{column.name}</th>{#each column.values as value, p (p)}<td class="tnum">{value}</td>{/each}</tr>
            {/each}
          </tbody>
        </table>
      </div>
    </details>
  {/if}
</figure>

<style>
  figure {
    margin: 0;
  }
  .legend {
    display: flex;
    gap: 1.25rem;
    margin: 0 0 1rem;
    padding: 0;
    list-style: none;
    font-size: var(--text-xs);
    color: var(--ink-2);
  }
  .legend li {
    display: flex;
    align-items: center;
    gap: 0.4rem;
  }
  .legend i,
  .tip i {
    width: 10px;
    height: 10px;
    border-radius: 2px;
  }
  .plot {
    position: relative;
    border-bottom: 1px solid var(--rule-strong);
    margin-top: 1.5rem;
  }
  .line {
    position: absolute;
    inset-inline: 0;
    border-top: 1px solid var(--rule);
  }
  .line b {
    position: absolute;
    top: -0.65rem;
    padding-right: 0.4rem;
    background: var(--paper);
    font-size: var(--text-xs);
    line-height: 1.25rem;
    font-weight: 400;
    color: var(--ink-3);
  }
  .columns,
  .ticks {
    position: relative;
    display: flex;
    height: 100%;
  }
  .indent {
    margin-left: 2rem;
  }
  .column {
    flex: 1 1 0;
    min-width: 0;
    display: flex;
    align-items: flex-end;
    justify-content: center;
    padding-inline: 1px;
  }
  .column.active {
    background: var(--panel);
  }
  .stack {
    position: relative;
    display: flex;
    flex-direction: column-reverse;
    gap: 2px;
    width: 100%;
    max-width: 24px;
  }
  .stack i {
    min-height: 2px;
  }
  .stack i:last-child {
    border-radius: 4px 4px 0 0;
  }
  .total {
    position: absolute;
    inset: auto 0 100%;
    padding-bottom: 0.2rem;
    font-size: var(--text-xs);
    font-weight: 600;
    text-align: center;
  }
  .ticks {
    height: auto;
    padding-top: 0.4rem;
    font-size: var(--text-xs);
    color: var(--ink-3);
  }
  .ticks span {
    flex: 1 1 0;
    width: 0;
    display: flex;
    justify-content: center;
    white-space: nowrap;
  }
  /* Narrow columns: keep the outer labels inside the plot. */
  .many span:first-child {
    justify-content: flex-start;
  }
  .many span:last-child {
    justify-content: flex-end;
  }
  .tip {
    position: absolute;
    z-index: 2;
    bottom: calc(100% - 1.5rem);
    left: calc(2rem + var(--x) * (100% - 2rem) + 14px);
    display: grid;
    gap: 0.15rem;
    padding: 0.5rem 0.7rem;
    border-radius: var(--radius-sm);
    background: var(--ink);
    color: var(--paper);
    font-size: var(--text-xs);
    white-space: nowrap;
    pointer-events: none;
  }
  .tip.flip {
    transform: translateX(calc(-100% - 28px));
  }
  .tip .row {
    display: flex;
    align-items: center;
    gap: 0.35rem;
  }
  details {
    margin-top: 0.75rem;
    font-size: var(--text-xs);
    color: var(--ink-2);
  }
  summary {
    width: max-content;
    padding-block: 0.75rem;
  }
  .scroll {
    max-height: 16rem;
    overflow: auto;
  }
  table {
    border-collapse: collapse;
  }
  th,
  td {
    padding: 0.2rem 1.5rem 0.2rem 0;
    text-align: left;
    font-weight: 400;
  }
  thead th {
    font-weight: 600;
  }
</style>

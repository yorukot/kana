<script lang="ts">
  // Estimated recall after the last review, from the FSRS model. Other cards
  // can be drawn faintly behind the selected one for comparison.
  import { percent, plural } from '../lib/format'
  import type { Card, Curve } from '../lib/types'

  interface Props {
    card: Card
    others?: Card[]
    curve: Curve
    name: string
    height?: number
  }
  let { card, others = [], curve, name, height = 220 }: Props = $props()

  const DAY = 86_400_000
  const FLOOR = 0.5
  const pad = { top: 14, right: 16, bottom: 34, left: 44 }

  let width = $state(600)
  const recall = (stability: number, days: number) => (1 + (curve.factor * days) / stability) ** curve.decay
  const since = (c: Card) => Math.max(0, (Date.now() - new Date(c.lastReviewAt!).getTime()) / DAY)
  const planned = $derived(Math.max(0, (new Date(card.dueAt!).getTime() - new Date(card.lastReviewAt!).getTime()) / DAY))
  const elapsed = $derived(since(card))
  const span = $derived(Math.max(2, Math.ceil(Math.max(planned, elapsed) * 1.35)))

  const x = (days: number) => pad.left + (days / span) * (width - pad.left - pad.right)
  const y = (r: number) => pad.top + ((1 - Math.max(FLOOR, r)) / (1 - FLOOR)) * (height - pad.top - pad.bottom)
  const path = (stability: number) =>
    Array.from({ length: 81 }, (_, i) => (i / 80) * span)
      .map((d, i) => `${i ? 'L' : 'M'}${x(d).toFixed(1)} ${y(recall(stability, d)).toFixed(1)}`)
      .join('')

  const ticks = $derived.by(() => {
    const step = [1, 2, 5, 7, 14, 30, 60, 90, 180, 365, 730, 1825].find((s) => span / s <= (width < 480 ? 4 : 7)) ?? 3650
    return Array.from({ length: Math.floor(span / step) + 1 }, (_, i) => i * step)
  })

  let hover = $state<number>()
  function move(event: PointerEvent & { currentTarget: SVGSVGElement }) {
    const at = ((event.clientX - event.currentTarget.getBoundingClientRect().left - pad.left) / (width - pad.left - pad.right)) * span
    hover = at < 0 || at > span ? undefined : at
  }
  function keydown(event: KeyboardEvent) {
    const step = { ArrowLeft: -1, ArrowRight: 1 }[event.key]
    if (!step) return
    event.preventDefault()
    hover = Math.min(span, Math.max(0, Math.round(((hover ?? elapsed) + (step * span) / 20) * 10) / 10))
  }
  const dayText = (d: number) => (d < 1 ? `${Math.round(d * 24)} h` : plural(Math.round(d * 10) / 10, 'day'))
</script>

<div class="wrap" bind:clientWidth={width}>
  <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
  <svg
    {width}
    {height}
    role="img"
    tabindex="0"
    aria-label="Estimated chance of remembering {name}: {percent(recall(card.stability, elapsed))} now, {dayText(elapsed)} after the last review. It reaches {percent(curve.retention)} after {dayText(card.stability * ((curve.retention ** (1 / curve.decay) - 1) / curve.factor))}."
    onpointermove={move}
    onpointerleave={() => (hover = undefined)}
    onkeydown={keydown}
    onblur={() => (hover = undefined)}
  >
    {#each [0.5, 0.75, 1] as r (r)}
      <line class="rule" x1={pad.left} x2={width - pad.right} y1={y(r)} y2={y(r)} />
      <text x={pad.left - 8} y={y(r) + 4} text-anchor="end">{percent(r)}</text>
    {/each}
    {#each ticks as t (t)}<text x={x(t)} y={height - pad.bottom + 18} text-anchor="middle">{t}</text>{/each}
    <text x={width - pad.right} y={height - 2} text-anchor="end">days since the last review</text>

    {#each others as other (other.id)}<path class="other" d={path(other.stability)} />{/each}
    <line class="target" x1={pad.left} x2={width - pad.right} y1={y(curve.retention)} y2={y(curve.retention)} />
    <text class="target-label" x={width - pad.right} y={y(curve.retention) - 7} text-anchor="end">review at {percent(curve.retention)}</text>
    <path class="main" d={path(card.stability)} />

    <circle class="now" cx={x(elapsed)} cy={y(recall(card.stability, elapsed))} r="5.5" />
    {#if hover === undefined}
      <text class="value" x={x(elapsed) + (elapsed > span * 0.75 ? -11 : 11)} y={y(recall(card.stability, elapsed)) + 20} text-anchor={elapsed > span * 0.75 ? 'end' : 'start'}>
        {percent(recall(card.stability, elapsed))} now
      </text>
    {:else}
      <line class="cross" x1={x(hover)} x2={x(hover)} y1={pad.top} y2={height - pad.bottom} />
      <circle class="probe" cx={x(hover)} cy={y(recall(card.stability, hover))} r="4.5" />
      <text class="value" x={x(hover) + (hover > span * 0.7 ? -11 : 11)} y={height - pad.bottom - 12} text-anchor={hover > span * 0.7 ? 'end' : 'start'}>
        {percent(recall(card.stability, hover))} after {dayText(hover)}
      </text>
    {/if}
  </svg>
</div>

<style>
  .wrap {
    width: 100%;
    min-width: 0;
  }
  svg {
    display: block;
    touch-action: pan-y;
  }
  text {
    font-size: 0.8125rem;
    fill: var(--ink-3);
    font-variant-numeric: tabular-nums;
  }
  .rule {
    stroke: var(--rule);
  }
  path {
    fill: none;
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  .other {
    stroke: var(--rule-strong);
    stroke-width: 1;
    opacity: 0.55;
  }
  .main {
    stroke: var(--blue);
    stroke-width: 2;
  }
  .target {
    stroke: var(--ink-2);
    stroke-width: 1.5;
    stroke-dasharray: 6 4;
  }
  .target-label {
    fill: var(--ink-2);
    paint-order: stroke;
    stroke: var(--paper);
    stroke-width: 4px;
  }
  .now,
  .probe {
    fill: var(--blue);
    stroke: var(--paper);
    stroke-width: 2;
  }
  .cross {
    stroke: var(--ink-3);
  }
  .value {
    font-weight: 600;
    fill: var(--ink);
    paint-order: stroke;
    stroke: var(--paper);
    stroke-width: 4px;
  }
</style>

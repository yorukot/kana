<script lang="ts">
  // The practice square: one cell of manuscript paper with dashed centre lines
  // and a narrow gutter beside it, where furigana (the reading) is written.
  import type { Snippet } from 'svelte'
  import { batsu, maru } from '../lib/marks'

  interface Props {
    kana?: string
    reading?: string
    mark?: 'correct' | 'wrong'
    label?: string
    children?: Snippet
  }
  let { kana, reading = '', mark, label, children }: Props = $props()
</script>

<div class="frame" role={label ? 'img' : undefined} aria-label={label}>
  <div class="square">
    {#if kana}
      {#key kana}<span class="kana" class:pair={[...kana].length > 1} lang="ja">{kana}</span>{/key}
    {/if}
    {@render children?.()}
    {#if mark === 'correct'}
      <svg class="maru" viewBox="0 0 120 120" aria-hidden="true"><path d={maru} pathLength="1" /></svg>
    {:else if mark === 'wrong'}
      <svg class="batsu" viewBox="0 0 60 60" aria-hidden="true"><path d={batsu} pathLength="1" /></svg>
    {/if}
  </div>
  <div class="ruby">
    {#if reading}<span class="reading">{reading}</span>{/if}
  </div>
</div>

<style>
  .frame {
    --size: min(100cqw / 1.24, 100cqh, 23rem);
    display: grid;
    grid-template-columns: var(--size) calc(var(--size) * 0.24);
    height: var(--size);
    width: max-content;
  }
  .square,
  .ruby {
    position: relative;
    display: grid;
    place-items: center;
    border: 1.5px solid var(--rule-strong);
  }
  .square {
    container-type: size;
    background:
      linear-gradient(var(--rule) 50%, #0000 0) center / 1.5px 12px repeat-y,
      linear-gradient(90deg, var(--rule) 50%, #0000 0) center / 12px 1.5px repeat-x;
  }
  .ruby {
    border-left: 0;
    container-type: size;
  }
  .kana {
    position: relative;
    font-family: var(--kana);
    font-size: 80cqmin;
    line-height: 1;
    user-select: none;
    animation: write 160ms ease-out;
  }
  .kana.pair {
    font-size: 46cqmin;
    letter-spacing: -0.02em;
  }
  .reading {
    font-family: var(--font-klee);
    font-size: min(46cqw, 2.25rem);
    line-height: 1;
    color: var(--red-ink);
    animation: write 200ms ease-out;
  }
  svg {
    position: absolute;
    overflow: visible;
    fill: none;
    stroke: var(--red);
    stroke-linecap: round;
    stroke-linejoin: round;
    pointer-events: none;
  }
  path {
    stroke-dasharray: 1;
    animation: draw 380ms cubic-bezier(0.5, 0.1, 0.3, 1);
  }
  .maru {
    inset: -5%;
    width: 110%;
    stroke-width: 3.4;
  }
  .batsu {
    top: 5%;
    right: 5%;
    width: 17%;
    stroke-width: 6;
  }
  .batsu path {
    animation-duration: 260ms;
  }
  @keyframes draw {
    from {
      stroke-dashoffset: 1;
    }
    to {
      stroke-dashoffset: 0;
    }
  }
  @keyframes write {
    from {
      opacity: 0;
      transform: translateY(4px);
    }
  }
</style>

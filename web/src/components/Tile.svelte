<script lang="ts">
  // One character drawn in its memory state. Every state has its own shape, so
  // it can be read without colour:
  //   new     traced outline, like the model characters in a practice book
  //   fresh   ink, lighter as the estimated recall falls
  //   due     ink with a folded corner
  //   strong  ink with a ring
  //   slippery adds a wavy underline to any of them
  import type { Status } from '../lib/types'

  interface Props {
    kana: string
    status: Status
    recall: number | null
    slippery?: boolean
  }
  let { kana, status, recall, slippery = false }: Props = $props()

  // Never fainter than 58%, so every learned character stays legible.
  const ink = $derived(Math.round(58 + 42 * Math.min(1, Math.max(0, ((recall ?? 1) - 0.6) / 0.35))))
</script>

<span class="tile {status}" class:slippery style:--depth="{ink}%">
  <span class="kana" lang="ja">{kana}</span>
</span>

<style>
  .tile {
    position: relative;
    display: grid;
    place-items: center;
    width: 100%;
    height: 100%;
    container-type: size;
  }
  .kana {
    font-family: var(--kana);
    font-size: 66cqmin;
    line-height: 1;
    color: color-mix(in srgb, var(--ink) var(--depth), var(--paper));
  }
  .new .kana {
    color: transparent;
    -webkit-text-stroke: max(0.75px, 1.3cqmin) var(--ink-3);
  }
  .due::after {
    content: '';
    position: absolute;
    top: 0;
    right: 0;
    width: max(7px, 24cqmin);
    aspect-ratio: 1;
    background: var(--red);
    clip-path: polygon(0 0, 100% 0, 100% 100%);
  }
  .strong::before {
    content: '';
    position: absolute;
    height: 88cqmin;
    aspect-ratio: 1;
    border: max(1px, 2.4cqmin) solid var(--blue);
    border-radius: 50%;
  }
  .slippery .kana {
    text-decoration: underline wavy var(--red);
    text-decoration-thickness: max(1px, 3cqmin);
    text-underline-offset: 0.04em;
    text-decoration-skip-ink: none;
  }
  .strong .kana {
    font-size: 56cqmin;
  }
  @media (forced-colors: active) {
    .new .kana {
      color: GrayText;
      -webkit-text-stroke: 0;
    }
  }
</style>

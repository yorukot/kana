<script lang="ts">
  // Explains the marks on the character tiles.
  import { statusNames } from '../lib/status'
  import type { Status } from '../lib/types'
  import Tile from './Tile.svelte'

  interface Props {
    counts?: Record<Status | 'slippery', number>
  }
  let { counts }: Props = $props()

  const examples: [Status, number | null][] = [
    ['new', null],
    ['fresh', 0.9],
    ['due', 0.7],
    ['strong', 1],
  ]
</script>

<ul aria-label="What the marks mean">
  {#each examples as [status, recall] (status)}
    <li><i><Tile kana="あ" {status} {recall} /></i>{statusNames[status]} {#if counts}<b class="tnum">{counts[status]}</b>{/if}</li>
  {/each}
  {#if counts}
    <li><i><Tile kana="あ" status="fresh" recall={1} slippery /></i>Often forgotten <b class="tnum">{counts.slippery}</b></li>
  {/if}
</ul>

<style>
  ul {
    display: flex;
    flex-wrap: wrap;
    gap: 0.6rem 1.5rem;
    margin: 0;
    padding: 0;
    list-style: none;
    font-size: var(--text-sm);
    color: var(--ink-2);
  }
  li {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }
  b {
    font-weight: 600;
    color: var(--ink);
  }
  i {
    width: 2rem;
    height: 2rem;
    border: 1.5px solid var(--rule);
    font-style: normal;
  }
</style>

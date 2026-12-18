<script lang="ts">
  // A small gojūon sheet: the whole script at a glance, one column per row of
  // the syllabary. Purely visual; the numbers beside it carry the information.
  import { character, glyph, rows } from '../lib/kana'
  import type { Cell, Track } from '../lib/types'
  import Tile from './Tile.svelte'

  let { cells, track }: { cells: Cell[]; track: Track } = $props()
</script>

<div class="sheet" aria-hidden="true">
  {#each cells as cell (cell.kanaId)}
    {@const c = character(cell.kanaId)}
    <span style:grid-column={rows.indexOf(c.row) + 1} style:grid-row={c.column + 1}>
      <Tile kana={glyph(c, track)} status={cell.status} recall={cell.recall} />
    </span>
  {/each}
</div>

<style>
  .sheet {
    display: grid;
    grid-template-columns: repeat(11, minmax(0, 1fr));
    border-top: 1px solid var(--rule);
    border-left: 1px solid var(--rule);
    /* Empty cells of the sheet, drawn to match the real ones. */
    background:
      linear-gradient(var(--rule) 1px, #0000 0) 0 -1px / 100% 20%,
      linear-gradient(90deg, var(--rule) 1px, #0000 0) -1px 0 / calc(100% / 11) 100%;
    border-right: 1px solid var(--rule);
    border-bottom: 1px solid var(--rule);
  }
  span {
    aspect-ratio: 1;
    min-width: 0;
  }
</style>

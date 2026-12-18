<script lang="ts">
  // One quiet line under the navigation: offline, unsent answers, conflicts,
  // and app updates. Nothing is shown when everything is fine.
  import CloudOff from '@lucide/svelte/icons/cloud-off'
  import CloudUpload from '@lucide/svelte/icons/cloud-upload'
  import History from '@lucide/svelte/icons/history'
  import RefreshCw from '@lucide/svelte/icons/refresh-cw'
  import TriangleAlert from '@lucide/svelte/icons/triangle-alert'
  import { app } from '../lib/app.svelte'
  import { plural } from '../lib/format'
  import { pwa } from '../lib/pwa.svelte'
  import { sync } from '../lib/sync.svelte'
</script>

<div class="notices" role="status">
  {#if !app.online}
    <p class="gutter">
      <CloudOff size={18} aria-hidden="true" />
      <span>
        You are offline.
        {#if sync.pending > 0}{plural(sync.pending, 'answer')} saved on this device will be sent when you reconnect.{:else}You can keep practising.{/if}
      </span>
    </p>
  {:else if sync.pending > 0}
    <p class="gutter">
      <CloudUpload size={18} aria-hidden="true" />
      <span>Sending {plural(sync.pending, 'answer')}…</span>
    </p>
  {/if}
  {#if sync.volatile}
    <p class="gutter">
      <TriangleAlert size={18} aria-hidden="true" />
      <span>This browser blocks storage. Answers given offline are lost if you close the page.</span>
    </p>
  {/if}
  {#if sync.rejected.length > 0}
    <p class="gutter">
      <TriangleAlert size={18} aria-hidden="true" />
      <span>{plural(sync.rejected.length, 'answer')} could not be recorded. <a href="/settings">See why</a></span>
    </p>
  {/if}
  {#if sync.superseded > 0}
    <p class="gutter">
      <History size={18} aria-hidden="true" />
      <span>
        {plural(sync.superseded, 'offline answer')} kept as history only, because you had already reviewed
        {sync.superseded === 1 ? 'that card' : 'those cards'} later on another device.
      </span>
      <button type="button" onclick={() => (sync.superseded = 0)}>Got it</button>
    </p>
  {/if}
  {#if pwa.updateReady}
    <p class="gutter">
      <RefreshCw size={18} aria-hidden="true" />
      <span>A new version of Kana is ready.</span>
      <button type="button" onclick={() => pwa.applyUpdate()}>Update now</button>
    </p>
  {/if}
</div>

<style>
  p {
    display: flex;
    align-items: center;
    gap: 0.6rem;
    margin: 0;
    padding-block: 0.55rem;
    background: var(--panel);
    font-size: var(--text-sm);
    color: var(--ink);
  }
  p + p {
    border-top: 1.5px solid var(--paper);
  }
  p :global(svg) {
    flex: none;
    color: var(--ink-2);
  }
  a,
  button {
    display: inline-flex;
    align-items: center;
    min-height: 44px;
    margin-block: -6px; /* a large target in a slim line */
    font-weight: 600;
    text-decoration: underline;
    text-underline-offset: 3px;
    white-space: nowrap;
  }
</style>

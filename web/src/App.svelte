<script lang="ts">
  import Nav from './components/Nav.svelte'
  import Notices from './components/Notices.svelte'
  import Button from './components/Button.svelte'
  import { app } from './lib/app.svelte'
  import { router } from './lib/router.svelte'
  import Chart from './pages/Chart.svelte'
  import Login from './pages/Login.svelte'
  import Practice from './pages/Practice.svelte'
  import Settings from './pages/Settings.svelte'
  import Statistics from './pages/Statistics.svelte'
  import Today from './pages/Today.svelte'

  const pages: Record<string, { title: string; page: typeof Today }> = {
    '/': { title: 'Today', page: Today },
    '/chart': { title: 'Chart', page: Chart },
    '/statistics': { title: 'Statistics', page: Statistics },
    '/settings': { title: 'Settings', page: Settings },
  }
  const current = $derived(pages[router.path])
  const practising = $derived(router.path === '/practice')

  $effect(() => {
    const name = app.phase !== 'ready' ? '' : practising ? 'Practice' : current?.title
    document.title = name ? `${name} · Kana` : 'Kana'
  })
</script>

{#if app.phase === 'login'}
  <Login />
{:else if app.phase === 'unreachable'}
  <main class="gutter grid min-h-dvh place-content-center justify-items-center gap-4 text-center">
    <h1 class="text-xl">The server cannot be reached</h1>
    <p class="max-w-md text-ink-2">This device has no saved lessons yet. Connect once, and Kana will also work offline.</p>
    <Button kind="primary" onclick={() => location.reload()}>Try again</Button>
  </main>
{:else if app.phase === 'ready' && app.settings}
  {#if practising}
    {#key router.query.toString()}<Practice />{/key}
  {:else}
    <a href="#main" class="skip" onclick={(e) => { e.preventDefault(); document.getElementById('main')?.focus() }}>Skip to content</a>
    <Nav />
    <Notices />
    <main id="main" tabindex="-1" class="outline-none">
      {#if current}
        {@const Page = current.page}
        <Page />
      {:else}
        <div class="gutter grid min-h-[60dvh] place-content-center justify-items-center gap-4 text-center">
          <h1 class="text-xl">There is nothing on this page</h1>
          <Button href="/">Go to today</Button>
        </div>
      {/if}
    </main>
  {/if}
{/if}

<style>
  .skip {
    position: absolute;
    z-index: 30;
    left: 1rem;
    top: -4rem;
    padding: 0.6rem 1rem;
    background: var(--ink);
    color: var(--paper);
  }
  .skip:focus {
    top: 0.75rem;
  }
  main {
    padding-bottom: 4rem;
  }
  @media (max-width: 51.99rem) {
    main:not(.gutter) {
      padding-bottom: calc(6rem + env(safe-area-inset-bottom));
    }
  }
</style>

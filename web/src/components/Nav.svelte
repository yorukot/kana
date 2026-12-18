<script lang="ts">
  import ChartSpline from '@lucide/svelte/icons/chart-spline'
  import Grid3x3 from '@lucide/svelte/icons/grid-3x3'
  import PencilLine from '@lucide/svelte/icons/pencil-line'
  import SlidersHorizontal from '@lucide/svelte/icons/sliders-horizontal'
  import { router } from '../lib/router.svelte'

  const links = [
    { href: '/', label: 'Today', icon: PencilLine },
    { href: '/chart', label: 'Chart', icon: Grid3x3 },
    { href: '/statistics', label: 'Statistics', icon: ChartSpline },
    { href: '/settings', label: 'Settings', icon: SlidersHorizontal },
  ]
</script>

<header class="gutter">
  <div class="inner wrap-page">
    <a href="/" class="brand" aria-label="Kana, go to today"><i lang="ja" data-kana="か"></i><i lang="ja" data-kana="な"></i></a>
    <nav aria-label="Main">
      {#each links as { href, label, icon: Icon } (href)}
        <a {href} aria-current={router.path === href ? 'page' : undefined}>
          <Icon size={21} strokeWidth={1.75} aria-hidden="true" />
          <span>{label}</span>
        </a>
      {/each}
    </nav>
  </div>
</header>

<style>
  .inner {
    display: flex;
    align-items: center;
    justify-content: space-between;
    height: 4.25rem;
  }
  .brand {
    display: grid;
    grid-auto-flow: column;
    font-family: 'Klee One';
    font-size: 1.35rem;
    line-height: 1;
    text-decoration: none;
  }
  /* Drawn by CSS, so that voice control and search only see the label. */
  .brand i::before {
    content: attr(data-kana);
  }
  .brand i {
    font-style: normal;
    display: grid;
    place-items: center;
    width: 2.1rem;
    height: 2.1rem;
    border: 1.5px solid var(--ink);
  }
  .brand i + i {
    border-left: 0;
  }
  nav {
    display: flex;
    gap: 0.35rem;
  }
  nav a {
    position: relative;
    display: flex;
    align-items: center;
    min-height: 44px;
    padding: 0 0.85rem;
    font-size: var(--text-sm);
    font-weight: 500;
    color: var(--ink-2);
    text-decoration: none;
  }
  nav a:hover {
    color: var(--ink);
  }
  nav a[aria-current] {
    color: var(--ink);
    font-weight: 600;
  }
  nav a[aria-current]::after {
    content: '';
    position: absolute;
    inset: auto 0.85rem 0.45rem;
    height: 2px;
    background: var(--red);
  }
  nav :global(svg) {
    display: none;
  }

  /* Phones: a tab bar within reach of the thumb. */
  @media (max-width: 51.99rem) {
    .inner {
      height: 3.5rem;
      justify-content: center;
    }
    nav {
      position: fixed;
      z-index: 20;
      inset: auto 0 0;
      display: grid;
      grid-template-columns: repeat(4, 1fr);
      gap: 0;
      padding-bottom: env(safe-area-inset-bottom);
      background: var(--paper);
      border-top: 1.5px solid var(--rule);
    }
    nav a {
      flex-direction: column;
      justify-content: center;
      gap: 0.15rem;
      min-height: 3.6rem;
      padding: 0.25rem;
      font-size: var(--text-xs);
    }
    nav a[aria-current]::after {
      inset: -1.5px 28% auto;
    }
    nav :global(svg) {
      display: block;
    }
  }
</style>

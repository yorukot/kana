<script lang="ts">
  import type { Snippet } from 'svelte'
  import type { HTMLButtonAttributes } from 'svelte/elements'

  interface Props extends HTMLButtonAttributes {
    kind?: 'primary' | 'outline' | 'quiet'
    href?: string
    /** Keeps the phone keyboard open by not taking focus from the input. */
    keepFocus?: boolean
    children: Snippet
  }
  let { kind = 'outline', href, keepFocus = false, children, class: extra = '', ...rest }: Props = $props()
</script>

{#if href}
  <a {href} class="btn {kind} {extra}">{@render children()}</a>
{:else}
  <button type="button" class="btn {kind} {extra}" onpointerdown={(e) => keepFocus && e.preventDefault()} {...rest}>
    {@render children()}
  </button>
{/if}

<style>
  .btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
    flex-shrink: 0;
    min-height: 48px;
    padding: 0.6rem 1.25rem;
    border: 1.5px solid transparent;
    border-radius: var(--radius-sm);
    font-size: var(--text-base);
    font-weight: 600;
    line-height: 1.2;
    text-align: center;
    text-decoration: none;
    transition:
      background-color 120ms,
      border-color 120ms,
      transform 80ms;
  }
  .btn:active:not(:disabled) {
    transform: translateY(1px);
  }
  .btn:disabled {
    opacity: 0.5;
  }
  .primary {
    background: var(--action);
    color: #fff;
  }
  .primary:hover:not(:disabled) {
    background: var(--action-hover);
  }
  .outline {
    border-color: var(--rule-strong);
    color: var(--ink);
  }
  .outline:hover:not(:disabled) {
    border-color: var(--ink-3);
    background: var(--panel);
  }
  .quiet {
    color: var(--ink-2);
    font-weight: 500;
  }
  .quiet:hover:not(:disabled) {
    background: var(--panel);
    color: var(--ink);
  }
  :global(.on-field) .outline {
    border-color: rgb(255 255 255 / 0.5);
    color: #fff;
  }
  :global(.on-field) .outline:hover:not(:disabled) {
    border-color: #fff;
    background: rgb(255 255 255 / 0.1);
  }
</style>

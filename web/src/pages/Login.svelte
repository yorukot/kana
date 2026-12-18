<script lang="ts">
  import { app } from '../lib/app.svelte'
  import { ApiError, OfflineError } from '../lib/api'
  import Button from '../components/Button.svelte'

  let password = $state('')
  let error = $state('')
  let busy = $state(false)
  let input: HTMLInputElement

  async function submit(event: SubmitEvent) {
    event.preventDefault()
    if (!password || busy) return
    busy = true
    error = ''
    try {
      await app.login(password)
    } catch (e) {
      error = e instanceof ApiError ? e.message : e instanceof OfflineError ? e.message : 'Something went wrong. Please try again.'
      input.select()
    } finally {
      busy = false
    }
  }
</script>

<!-- The cover of a school notebook: coloured board, squared pattern, label plate. -->
<main class="on-field">
  <div class="squares" aria-hidden="true">
    {#each 'かなカナ' as kana (kana)}<span lang="ja">{kana}</span>{/each}
  </div>
  <form onsubmit={submit}>
    <h1>Kana</h1>
    <label for="password">Password</label>
    <!-- svelte-ignore a11y_autofocus -->
    <input
      id="password"
      type="password"
      autocomplete="current-password"
      autofocus
      bind:value={password}
      bind:this={input}
      aria-invalid={error ? 'true' : undefined}
      aria-describedby="login-error"
    />
    <p id="login-error" role="alert">{error}</p>
    <Button kind="primary" type="submit" disabled={busy || !password} class="w-full">{busy ? 'Logging in…' : 'Log in'}</Button>
  </form>
</main>

<style>
  main {
    --cell: clamp(4.25rem, 20vw, 8rem);
    position: relative;
    isolation: isolate;
    overflow: hidden;
    min-height: 100dvh;
    display: grid;
    align-content: center;
    justify-items: center;
    padding: 1.5rem;
    background: var(--field);
  }
  .squares {
    position: relative;
    display: grid;
    grid-template-columns: repeat(4, var(--cell));
    margin-bottom: calc(var(--cell) / 2);
  }
  /* The squared pattern, hung from the lettering so that every line meets. */
  .squares::before {
    content: '';
    position: absolute;
    z-index: -1;
    inset: calc(var(--cell) * -20);
    background:
      linear-gradient(var(--field-line) 1px, #0000 0),
      linear-gradient(90deg, var(--field-line) 1px, #0000 0);
    background-size: var(--cell) var(--cell);
  }
  .squares span {
    display: grid;
    place-items: center;
    height: var(--cell);
    color: #fff;
    font-family: 'Klee One';
    font-size: calc(var(--cell) * 0.72);
    line-height: 1;
  }
  form {
    width: min(100%, 23rem);
    padding: 1.75rem;
    background: var(--paper);
    color: var(--ink);
    border-radius: var(--radius-sm);
  }
  h1 {
    margin-bottom: 1.25rem;
    font-size: var(--text-xl);
    line-height: 1;
  }
  label {
    font-size: var(--text-sm);
    font-weight: 500;
    color: var(--ink-2);
  }
  input {
    display: block;
    width: 100%;
    height: 48px;
    border: 0;
    border-bottom: 2px solid var(--ink);
    border-radius: 0;
    background: none;
    font-size: 1.25rem;
    outline-offset: 4px;
  }
  input:focus-visible {
    outline: 0;
    border-bottom: 3px solid var(--blue);
  }
  [role='alert'] {
    min-height: 1.5rem;
    margin-block: 0.4rem 0.9rem;
    font-size: var(--text-sm);
    color: var(--red-ink);
  }
</style>

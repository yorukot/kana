<script lang="ts">
  import Volume2 from '@lucide/svelte/icons/volume-2'
  import Button from '../components/Button.svelte'
  import Segmented from '../components/Segmented.svelte'
  import { app, describe } from '../lib/app.svelte'
  import { audio } from '../lib/audio.svelte'
  import { percent, plural } from '../lib/format'
  import { character, glyph, trackNames } from '../lib/kana'
  import { pwa } from '../lib/pwa.svelte'
  import { sync } from '../lib/sync.svelte'
  import { MODES, type Mode, type Settings } from '../lib/types'

  const s = $derived(app.settings!)
  let status = $state('')
  let failed = $state(false)
  let confirming = $state(false)
  let busy = $state(false)

  async function save(changes: Partial<Settings>) {
    status = ''
    failed = false
    try {
      await app.save(changes)
      status = 'Saved'
    } catch (e) {
      failed = true
      status = app.online ? describe(e) : 'Settings can only be changed while you are online.'
    }
  }

  /** Saves a number, or restores the old value when it is out of range. */
  function number(key: 'newPerDay' | 'newListeningPerDay' | 'sessionSize') {
    return (event: Event & { currentTarget: HTMLInputElement }) => {
      const input = event.currentTarget
      if (input.value === '' || !input.checkValidity()) {
        input.reportValidity()
        input.value = String(s[key])
        return
      }
      void save({ [key]: Number(input.value) })
    }
  }

  let retention = $state(0)
  $effect(() => {
    retention = Math.round(s.desiredRetention * 100)
  })

  const zones = Intl.supportedValuesOf('timeZone')
  const device = Intl.DateTimeFormat().resolvedOptions().timeZone
  // A short sample to compare the voices: one syllable after another.
  const sample = ['ka', 'shi', 'ne', 'ra']
  let turn = 0
  function listen() {
    const c = character(sample[turn++ % sample.length]!)
    void audio.play(c.sound, c.hiragana)
  }

  const modeNames: Record<Mode, string> = { mixed: 'Mixed', ...trackNames }

  async function logout() {
    busy = true
    try {
      await sync.flush()
      if (sync.pending > 0 && !confirming) {
        confirming = true // unsent answers would be lost
        return
      }
      await app.logout()
    } catch (e) {
      failed = true
      status = describe(e)
    } finally {
      busy = false
    }
  }
</script>

<div class="gutter">
  <div class="page">
    <div class="top">
      <h1 class="text-xl">Settings</h1>
      <p role="status" class:failed>{status}</p>
    </div>

    <section>
      <h2>Daily study</h2>
      <div class="row">
        <label for="new">New characters per day<small>Hiragana and katakana together</small></label>
        <input id="new" type="number" inputmode="numeric" min="0" max="46" required value={s.newPerDay} onchange={number('newPerDay')} />
      </div>
      <div class="row">
        <label for="listening">New sounds per day<small>For listening. A sound unlocks the day after you learn its character</small></label>
        <input id="listening" type="number" inputmode="numeric" min="0" max="45" required value={s.newListeningPerDay} onchange={number('newListeningPerDay')} />
      </div>
      <div class="row">
        <label for="size">Cards per session<small>Anything left over waits for the next session</small></label>
        <input id="size" type="number" inputmode="numeric" min="5" max="200" required value={s.sessionSize} onchange={number('sessionSize')} />
      </div>
      <div class="row choice">
        <span>Order of new characters</span>
        <Segmented
          legend="Order of new characters"
          value={s.newOrder}
          options={[{ value: 'hiragana-first', label: 'Hiragana first' }, { value: 'paired', label: 'あ with ア' }]}
          onchange={(newOrder) => save({ newOrder })}
        />
      </div>
      <div class="row choice">
        <span>Start with</span>
        <Segmented legend="Start with" value={s.defaultMode} options={MODES.map((m) => ({ value: m, label: modeNames[m] }))} onchange={(defaultMode) => save({ defaultMode })} />
      </div>
    </section>

    <section>
      <h2>Memory</h2>
      <div class="row stacked">
        <label for="retention">
          Target recall: <b class="tnum">{retention}%</b>
          <small>Cards come back when your chance of remembering them falls to this. Higher means more reviews. It applies from each card’s next review.</small>
        </label>
        <input id="retention" type="range" min="70" max="97" bind:value={retention} onchange={() => save({ desiredRetention: retention / 100 })} aria-valuetext={percent(retention / 100)} />
      </div>
      <div class="row">
        <label for="zone">
          Day starts at midnight in
          {#if device && device !== s.timezone}<small>This device is in {device}. <button type="button" class="link" onclick={() => save({ timezone: device })}>Use it</button></small>{/if}
        </label>
        <select id="zone" value={s.timezone} onchange={(e) => save({ timezone: e.currentTarget.value })}>
          {#if !zones.includes(s.timezone)}<option>{s.timezone}</option>{/if}
          {#each zones as zone (zone)}<option>{zone}</option>{/each}
        </select>
      </div>
    </section>

    <section>
      <h2>Practice</h2>
      <div class="row">
        <label for="advance">Continue by itself after a correct answer<small>Turn this off to choose Hard, Good or Easy in your own time</small></label>
        <input id="advance" type="checkbox" role="switch" checked={s.autoAdvance} onchange={(e) => save({ autoAdvance: e.currentTarget.checked })} />
      </div>
      <div class="row">
        <label for="autoplay">Play the pronunciation after each answer</label>
        <input id="autoplay" type="checkbox" role="switch" checked={s.autoPlay} onchange={(e) => save({ autoPlay: e.currentTarget.checked })} />
      </div>
    </section>

    <section>
      <h2>Sound</h2>
      <div class="row stacked">
        <span>
          Voice
          <small>
            {#if s.voice === 'clear'}
              The clearest recordings. The speaker does not say whether Japanese is their first language.
            {:else}
              Older and noisier recordings by a speaker who states that Japanese is their first language.
            {/if}
          </small>
        </span>
        <div class="typeface">
          <Segmented
            legend="Voice"
            value={s.voice}
            options={[{ value: 'clear', label: 'Clear' }, { value: 'archive', label: 'Archive' }]}
            onchange={(voice) => save({ voice })}
          />
          <Button onclick={() => listen()}><Volume2 size={20} aria-hidden="true" /> Listen</Button>
        </div>
      </div>
    </section>

    <section>
      <h2>Appearance</h2>
      <div class="row stacked">
        <span>Kana typeface <small>Textbook follows handwriting. Gothic and mincho are what you meet on signs and in books.</small></span>
        <div class="typeface">
          <Segmented
            legend="Kana typeface"
            value={s.kanaFont}
            options={[{ value: 'textbook', label: 'Textbook' }, { value: 'gothic', label: 'Gothic' }, { value: 'mincho', label: 'Mincho' }]}
            onchange={(kanaFont) => save({ kanaFont })}
          />
          <span class="sample" lang="ja" aria-hidden="true">きさふりそ</span>
        </div>
      </div>
      <div class="row choice">
        <span>Theme</span>
        <Segmented
          legend="Theme"
          value={s.theme}
          options={[{ value: 'system', label: 'System' }, { value: 'light', label: 'Light' }, { value: 'dark', label: 'Dark' }]}
          onchange={(theme) => save({ theme })}
        />
      </div>
    </section>

    <section>
      <h2>This device</h2>
      {#if pwa.installPrompt}
        <div class="row">
          <span>Install Kana as an app</span>
          <Button onclick={() => pwa.install()}>Install</Button>
        </div>
      {/if}
      <div class="row">
        <span>
          {#if sync.pending > 0}{plural(sync.pending, 'answer')} waiting to be sent{:else}All answers are saved on the server{/if}
          <small>Answers you give offline are kept here until they are sent.</small>
        </span>
        {#if sync.pending > 0}<Button onclick={() => app.ping()}>Send now</Button>{/if}
      </div>
      {#if sync.rejected.length > 0}
        <div class="row stacked">
          <span>{plural(sync.rejected.length, 'answer')} refused by the server</span>
          <ul>
            {#each sync.rejected as entry (entry.seq)}
              {@const [track, kana] = entry.event.cardId.split(':')}
              <li>
                {#if track && kana && track in trackNames}{trackNames[track as keyof typeof trackNames]} {glyph(character(kana), track as keyof typeof trackNames)}{:else}{entry.event.cardId}{/if}:
                {entry.rejected}
              </li>
            {/each}
          </ul>
          <Button onclick={() => sync.dismissRejected()}>Remove them</Button>
        </div>
      {/if}
      <div class="row">
        <span>
          Log out
          <small>
            {#if confirming}{plural(sync.pending, 'answer')} could not be sent. Logging out deletes {sync.pending === 1 ? 'it' : 'them'} for good.
            {:else if !app.online}You need a connection to log out.
            {:else}This also removes your saved lessons from this device.{/if}
          </small>
        </span>
        <Button onclick={logout} disabled={busy || !app.online}>{confirming ? 'Log out and delete' : 'Log out'}</Button>
      </div>
    </section>

    <p class="about">
      Kana {app.version}. Pronunciation: <a href="https://commons.wikimedia.org/wiki/Category:Lingua_Libre_pronunciation_by_Fukujinzuke">Fukujinzuke</a>, Lingua Libre
      (<a href="https://creativecommons.org/licenses/by/4.0/">CC BY 4.0</a>, trimmed and levelled), and Hakatanoshio117117, Wikimedia Commons (public domain). Scheduling by FSRS.
    </p>
  </div>
</div>

<style>
  .page {
    max-width: 42rem;
    margin-inline: auto;
  }
  .top {
    position: sticky;
    z-index: 5;
    top: 0;
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 1rem;
    padding-block: 1.5rem 0.75rem;
    background: var(--paper);
  }
  [role='status'] {
    font-size: var(--text-sm);
    color: var(--ink-2);
    text-align: right;
  }
  .failed {
    color: var(--red-ink);
  }
  section {
    padding-block: 1rem 1.5rem;
  }
  h2 {
    margin-bottom: 0.25rem;
    font-size: var(--text-lg);
  }
  .row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem 2rem;
    min-height: 4rem;
    padding-block: 0.8rem;
    border-bottom: 1.5px solid var(--rule);
  }
  .row.stacked {
    flex-direction: column;
    align-items: stretch;
  }
  .row.choice {
    flex-wrap: wrap;
  }
  .row > :global(:first-child) {
    min-width: 0;
  }
  small {
    display: block;
    margin-top: 0.1rem;
    max-width: 52ch;
    font-size: var(--text-xs);
    line-height: 1.45;
    color: var(--ink-2);
  }
  input[type='number'],
  select {
    height: 44px;
    border: 1.5px solid var(--rule-strong);
    border-radius: var(--radius-sm);
    background: var(--paper);
    font-size: 1rem;
  }
  input[type='number'] {
    appearance: textfield;
    flex: none;
    width: 5rem;
    text-align: center;
    font-variant-numeric: tabular-nums;
  }
  input::-webkit-inner-spin-button {
    display: none;
  }
  select {
    min-width: 0;
    max-width: 15rem;
    padding-inline: 0.6rem;
  }
  input[type='range'] {
    width: 100%;
    height: 44px;
    margin: 0;
    accent-color: var(--blue);
  }
  input[role='switch'] {
    flex: none;
    position: relative;
    appearance: none;
    width: 50px;
    height: 30px;
    border: 1.5px solid var(--ink-3);
    border-radius: 15px;
    cursor: pointer;
    transition: background-color 120ms;
  }
  input[role='switch']::before {
    content: '';
    position: absolute;
    top: 4.5px;
    left: 5px;
    width: 18px;
    height: 18px;
    border-radius: 50%;
    background: var(--ink-3);
    transition: transform 140ms;
  }
  input[role='switch']:checked {
    border-color: var(--field);
    background: var(--field);
  }
  input[role='switch']:checked::before {
    background: #fff;
    transform: translateX(19px);
  }
  .link {
    font-weight: 600;
    color: var(--ink);
    text-decoration: underline;
    text-underline-offset: 3px;
  }
  .typeface {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.5rem 1.5rem;
  }
  .sample {
    font-family: var(--kana);
    font-size: 2rem;
    line-height: 1.2;
    letter-spacing: 0.08em;
  }
  ul {
    margin: 0;
    padding-left: 1.2rem;
    font-size: var(--text-sm);
  }
  .about {
    padding-block: 0.5rem 1rem;
    font-size: var(--text-xs);
    color: var(--ink-3);
  }
</style>

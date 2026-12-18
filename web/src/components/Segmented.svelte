<script lang="ts" generics="T extends string">
  interface Props {
    legend: string
    options: readonly { value: T; label: string; note?: string }[]
    value: T
    onchange: (value: T) => void
    onField?: boolean
  }
  let { legend, options, value, onchange, onField = false }: Props = $props()
  const name = $props.id()
</script>

<fieldset class="seg" class:on-field={onField}>
  <legend class="sr-only">{legend}</legend>
  {#each options as option (option.value)}
    <label class:active={option.value === value}>
      <input type="radio" {name} value={option.value} checked={option.value === value} onchange={() => onchange(option.value)} />
      <span class="label">{option.label}</span>
      {#if option.note !== undefined}<span class="note tnum">{option.note}</span>{/if}
    </label>
  {/each}
</fieldset>

<style>
  .seg {
    --line: var(--rule-strong);
    --active: var(--ink);
    --active-text: var(--paper);
    --text: var(--ink);
    --note: var(--ink-3);
    display: flex;
    min-width: 0;
    margin: 0;
    padding: 0;
    border: 1.5px solid var(--line);
    border-radius: var(--radius-sm);
  }
  .seg.on-field {
    --line: rgb(255 255 255 / 0.45);
    --active: #fff;
    --active-text: var(--field-deep);
    --text: #fff;
    --note: var(--on-field-2);
  }
  label {
    position: relative;
    flex: 1 1 auto;
    display: flex;
    flex-direction: column;
    justify-content: center;
    min-height: 44px;
    padding: 0.3rem 0.75rem;
    font-size: var(--text-sm);
    line-height: 1.25;
    font-weight: 500;
    color: var(--text);
    cursor: pointer;
    white-space: nowrap;
    transition: background-color 120ms;
  }
  label + label {
    border-left: 1.5px solid var(--line);
  }
  label:hover:not(.active) {
    background: color-mix(in srgb, var(--text) 8%, transparent);
  }
  .active {
    background: var(--active);
    color: var(--active-text);
  }
  .note {
    font-size: var(--text-xs);
    font-weight: 400;
    color: var(--note);
  }
  .active .note {
    color: inherit;
    opacity: 0.78;
  }
  input {
    position: absolute;
    inset: 0;
    opacity: 0;
    cursor: pointer;
  }
  label:has(:focus-visible) {
    outline: 2px solid var(--text);
    outline-offset: 2px;
    z-index: 1;
  }
  @media (max-width: 26rem) {
    label {
      padding-inline: 0.5rem;
    }
  }
</style>

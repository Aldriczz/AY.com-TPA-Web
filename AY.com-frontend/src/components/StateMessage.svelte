<script lang="ts">
  import { createEventDispatcher } from "svelte";

  export let title: string;
  export let text = "";
  export let action = "";
  export let error = false;

  const dispatch = createEventDispatcher();
</script>

<div class="state" class:error role={error ? "alert" : undefined}>
  <h2>{title}</h2>
  {#if text}<p>{text}</p>{/if}
  {#if action}
    <button type="button" class="btn" on:click={() => dispatch("action")}>{action}</button>
  {/if}
</div>

<style>
  .state {
    display: grid;
    justify-items: start;
    gap: var(--s2);
    padding: var(--s6) var(--s5);
    border: 1px dashed var(--border-strong);
    border-radius: var(--r2);
  }

  .error {
    border: 1px solid var(--error-color);
    background: var(--error-soft);
  }

  h2 {
    font-size: var(--t-lg);
  }

  p {
    max-width: 46ch;
    color: var(--text-secondary);
  }

  .btn {
    margin-top: var(--s2);
  }
</style>

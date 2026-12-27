<script>
  import { onMount } from "svelte";
  import Icon from "./Icon.svelte";

  export let type = "info";
  export let message = "";
  export let autoDismiss = true;
  export let dismissTime = 5000;

  let visible = true;

  const closeAlert = () => {
    visible = false;
  };

  onMount(() => {
    if (autoDismiss && message) {
      const timer = setTimeout(() => {
        closeAlert();
      }, dismissTime);

      return () => clearTimeout(timer);
    }
  });
</script>

{#if message && visible}
  <div class="alert alert-{type}" role="alert">
    <span class="alert-text">{message}</span>
    <button type="button" class="icon-btn" on:click={closeAlert} aria-label="Close"><Icon name="close" size={18} /></button>
  </div>
{/if}

<style>
  .alert {
    display: flex;
    align-items: center;
    gap: var(--s2);
    margin-bottom: var(--s4);
    padding: var(--s1) var(--s1) var(--s1) var(--s4);
    border: 1px solid var(--accent-color);
    border-radius: var(--r2);
    background: var(--accent-soft);
    color: var(--text-primary);
    font-size: 0.9375rem;
  }

  .alert-text {
    flex: 1;
    min-width: 0;
    padding: var(--s2) 0;
  }

  .alert-success {
    border-color: var(--success-color);
    background: var(--success-soft);
  }

  .alert-warning {
    border-color: var(--warning-color);
    background: var(--warning-soft);
  }

  .alert-error {
    border-color: var(--error-color);
    background: var(--error-soft);
  }

  .icon-btn {
    color: inherit;
  }
</style>

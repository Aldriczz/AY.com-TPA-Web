<script lang="ts">
  export let type:  "text" | "email" | "password" | "number" | "file" | "file" = "text";
  export let name;
  export let value = "";
  export let placeholder = "";
  export let required = false;
  export let disabled = false;
  export let label = "";
  export let error = "";

  import { createEventDispatcher } from "svelte";
  const dispatch = createEventDispatcher();

  function handleInput(event : any) {
    dispatch("input", event.target.value);
  }

  let focused = false;
</script>

<style>
  .input-container {
    margin-bottom: 1.25rem;
    width: 100%;
  }

  .label {
    display: block;
    margin-bottom: 0.5rem;
    font-size: 0.875rem;
    font-weight: 500;
    color: #374151;
  }

  .input-wrapper {
    position: relative;
    width: 100%;
  }

  .input {
    width: 100%;
    padding: 0.625rem 0.75rem;
    border: 1px solid #d1d5db;
    border-radius: 0.375rem;
    font-size: 1rem;
    line-height: 1.5;
    transition: all 0.2s ease;
    background-color: white;
    color: #1f2937;
    box-sizing: border-box;
  }

  .input:hover:not(:disabled) {
    border-color: #9ca3af;
  }

  .input:focus {
    outline: none;
    border-color: #646cff;
    box-shadow: 0 0 0 3px rgba(100, 108, 255, 0.25);
  }

  .input:disabled {
    background-color: #f3f4f6;
    cursor: not-allowed;
    opacity: 0.7;
  }

  .input.error {
    border-color: #ef4444;
  }

  .input.error:focus {
    box-shadow: 0 0 0 3px rgba(239, 68, 68, 0.25);
  }

  .error-message {
    margin-top: 0.5rem;
    color: #ef4444;
    font-size: 0.875rem;
  }

  .required {
    color: #ef4444;
    margin-left: 0.25rem;
  }

  @media (prefers-color-scheme: dark) {
    .label {
      color: rgba(255, 255, 255, 0.87);
    }

    .input {
      background-color: #1a1a1a;
      border-color: #3f3f46;
      color: rgba(255, 255, 255, 0.87);
    }

    .input:hover:not(:disabled) {
      border-color: #52525b;
    }

    .input:disabled {
      background-color: #27272a;
    }

    .error-message {
      color: #f87171;
    }
  }

  @media (max-width: 640px) {
    .input {
      padding: 0.5rem 0.625rem;
      font-size: 0.9375rem;
    }

    .label {
      font-size: 0.8125rem;
    }

    .error-message {
      font-size: 0.8125rem;
    }
  }

  @media (max-width: 480px) {
    .input-container {
      margin-bottom: 1rem;
    }

    .input {
      padding: 0.4375rem 0.5625rem;
      font-size: 0.875rem;
    }
  }
</style>

<div class="input-container">
  {#if label}
    <label for={name} class="label">
      {label}
      {#if required}
        <span class="required">*</span>
      {/if}
    </label>
  {/if}

  <div class="input-wrapper">
    <input
      id={name}
      class="input"
      class:error
      {type}
      {name}
      {placeholder}
      {required}
      {disabled}
      bind:value
      on:input={handleInput}
      on:focus={() => focused = true}
      on:blur={() => focused = false}
    />
  </div>

  {#if error}
    <div class="error-message" role="alert">{error}</div>
  {/if}
</div>
<script lang="ts">
  export let type:  "text" | "email" | "password" | "number" | "file" | "date" = "text";
  export let name: string;
  export let id = name;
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

  // An untouched form does not start with a column of red messages.
  let touched = false;
  $: visibleError = touched ? error : "";
</script>

<div class="field">
  {#if label}
    <label for={id}>
      {label}
      {#if required}
        <span class="required" aria-hidden="true">*</span>
      {/if}
    </label>
  {/if}
  <input
    {id}
    class="input"
    class:error={visibleError}
    {type}
    {name}
    {placeholder}
    {required}
    {disabled}
    aria-invalid={visibleError ? "true" : undefined}
    aria-describedby={visibleError ? `${id}-error` : undefined}
    bind:value
    on:input={handleInput}
    on:invalid={() => touched = true}
    on:blur={() => touched = true}
  />
  {#if visibleError}
    <p class="field-error" id="{id}-error">{visibleError}</p>
  {/if}
</div>

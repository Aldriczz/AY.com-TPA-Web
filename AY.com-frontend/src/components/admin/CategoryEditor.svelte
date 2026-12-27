<script lang="ts">
  import type { Time } from "../../lib/interface/interfaces";
  import { formatExactTimestamp } from "../../utils/helper";
  import { dialog } from "../../lib/actions/dialog";
  import Alert from "../Alert.svelte";
  import Icon from "../Icon.svelte";
  import StateMessage from "../StateMessage.svelte";

  type Item = { id: string; name: string; created_at?: Time | null };

  export let title: string;
  export let items: Item[];
  export let isLoading: boolean;
  export let error: string;
  export let success: string;
  export let showForm: boolean;
  export let isEditing: boolean;
  export let categoryName: string;
  export let onCreate: () => void;
  export let onEdit: (id: string) => void;
  export let onDelete: (id: string) => void;
  export let onSubmit: () => void;
  export let onClose: () => void;
  export let onRetry: () => void;
</script>

<div class="head">
  <h2>{title}</h2>
  <button type="button" class="btn primary small" on:click={onCreate}>Add a category</button>
</div>

{#if success}
  <Alert type="success" message={success} />
{/if}

{#if isLoading}
  <p class="end" role="status">Loading categories...</p>
{:else if error && items.length === 0}
  <StateMessage error title="Categories could not be loaded" text={error} action="Try again" on:action={onRetry} />
{:else if items.length === 0}
  <StateMessage title="No categories yet" text="People choose from this list when they post or start a community." />
{:else}
  {#if error && !showForm}
    <Alert type="error" message={error} />
  {/if}
  <ul class="sheet rows">
    {#each items as item (item.id)}
      <li>
        <span class="tag">{item.name}</span>
        <span class="hint">Added {formatExactTimestamp(item.created_at)}</span>
        <span class="actions">
          <button type="button" class="btn small" aria-label="Rename {item.name}" on:click={() => onEdit(item.id)}>Rename</button>
          <button type="button" class="btn small danger" aria-label="Delete {item.name}" on:click={() => onDelete(item.id)}>Delete</button>
        </span>
      </li>
    {/each}
  </ul>
{/if}

{#if showForm}
  <div class="overlay">
    <div class="dialog" aria-label={isEditing ? "Rename category" : "Add a category"} use:dialog={onClose}>
      <div class="dialog-head">
        <h2>{isEditing ? "Rename category" : "Add a category"}</h2>
        <button type="button" class="icon-btn" aria-label="Close form" on:click={onClose}><Icon name="close" /></button>
      </div>
      <form on:submit|preventDefault={onSubmit}>
        <div class="dialog-body">
          <div class="field">
            <label for="category-name">Name</label>
            <input class="input" id="category-name" type="text" autocomplete="off" bind:value={categoryName} required />
          </div>
          {#if error}<p class="field-error" role="alert">{error}</p>{/if}
        </div>
        <div class="dialog-foot">
          <button type="button" class="btn" on:click={onClose}>Cancel</button>
          <button type="submit" class="btn primary">{isEditing ? "Save name" : "Add category"}</button>
        </div>
      </form>
    </div>
  </div>
{/if}

<style>
  .head {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: var(--s2);
    margin-bottom: var(--s3);
  }

  h2 {
    font-size: var(--t-lg);
  }

  .rows {
    padding: var(--s1) 20px;
  }

  .rows .tag {
    flex: 1 1 180px;
    color: var(--text-primary);
    font-size: var(--t-base);
  }

  .rows .hint {
    flex: 1 1 150px;
  }
</style>

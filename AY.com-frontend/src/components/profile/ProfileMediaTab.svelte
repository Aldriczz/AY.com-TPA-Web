<script lang="ts">
  import { onMount } from "svelte";
  import type {User, Thread } from "../../lib/interface/interfaces";
  import { thread as threadAPI } from "../../lib/api/thread";
  import StateMessage from "../StateMessage.svelte";
  import NormalThreadContainer from "../thread/NormalThreadContainer.svelte";

  export let user: User;

  let threads: Thread[] = [];
  let isLoading = true;
  let error = "";

  onMount(async () => {
    await fetchUserMediaThreads();
  });

  async function fetchUserMediaThreads() {
    try {
      isLoading = true;
      error = "";
      const response = await threadAPI.getThreadsByUserId(user.user_id);
      if (response.success) {
        threads = response.data.threads || [];
      } else {
        error = "Failed to load media. Please try again.";
      }
    } catch (err) {
      console.error("Error fetching media:", err);
      error = "An error occurred while loading media.";
    } finally {
      isLoading = false;
    }
  }
</script>

{#if isLoading}
  <p class="sr-only" role="status">Loading media...</p>
  <div class="media-grid" aria-hidden="true">
    {#each [0, 1, 2, 3, 4, 5] as i (i)}
      <div class="skeleton-box"></div>
    {/each}
  </div>
{:else if error}
  <StateMessage error title="Media could not be loaded" text={error} action="Try again" on:action={fetchUserMediaThreads} />
{:else}
  <NormalThreadContainer {threads} {user} mediaOnly={true} on:threadDeleted={fetchUserMediaThreads} on:pinToggle={fetchUserMediaThreads} />
{/if}

<style>
  .media-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 190px), 1fr));
    gap: var(--s2);
  }

  .skeleton-box {
    aspect-ratio: 1;
    border-radius: var(--r2);
  }
</style>

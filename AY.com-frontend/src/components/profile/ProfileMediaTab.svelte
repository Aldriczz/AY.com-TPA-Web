<script lang="ts">
  import { onMount } from "svelte";
  import type {User, Thread } from "../../lib/interface/interfaces";
  import { thread as threadAPI } from "../../lib/api/thread";
  import { navigate } from "svelte-routing";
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
      const response = await threadAPI.getThreadsByUserId(user.user_id);
      console.log(response);
      if (response.success) {
        threads = response.data.threads;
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

<div class="media-container">
  {#if isLoading}
    <div class="media-grid">
      {#each Array(9) as _, i (i)}
        <div class="media-skeleton skeleton-box"></div>
      {/each}
    </div>
  {:else if error}
    <div class="error-message">
      <p>{error}</p>
      <button type="button" on:click={fetchUserMediaThreads}>Try Again</button>
    </div>
  {:else if threads}
    <NormalThreadContainer {threads} {user} mediaOnly={true} on:threadDeleted={fetchUserMediaThreads} on:pinToggle={fetchUserMediaThreads} />
  {:else}
    <div class="empty-state">
      <p>No media yet</p>
      <p class="empty-message">When you post with images, GIFs, or videos, they will appear here.</p>
    </div>
  {/if}
</div>

<style>
  .media-container {
    width: 100%;
  }

  .loading-container {
    display: flex;
    justify-content: center;
    padding: 40px 0;
  }

  .error-message {
    text-align: center;
    padding: 20px;
    color: var(--error-color);
  }

  .error-message button {
    background-color: var(--accent-color);
    color: white;
    padding: 8px 16px;
    border: none;
    border-radius: 20px;
    cursor: pointer;
    margin-top: 10px;
  }

  .media-grid {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 2px;
    padding: 2px;
  }

  .media-item {
    position: relative;
    aspect-ratio: 1;
    cursor: pointer;
    overflow: hidden;
    transition: opacity 0.2s;
  }

  .media-item:hover {
    opacity: 0.9;
  }

  .media-wrapper {
    width: 100%;
    height: 100%;
    position: relative;
    background-color: var(--bg-secondary);
  }

  .media-wrapper img,
  .media-wrapper video {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .play-icon {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    width: 40px;
    height: 40px;
    background-color: rgba(0, 0, 0, 0.5);
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    color: white;
    pointer-events: none;
  }

  .play-icon svg {
    width: 24px;
    height: 24px;
  }

  .gif-indicator {
    position: absolute;
    bottom: 8px;
    left: 8px;
    background-color: rgba(0, 0, 0, 0.7);
    color: white;
    font-size: 12px;
    padding: 2px 6px;
    border-radius: 4px;
    font-weight: bold;
    pointer-events: none;
  }

  .empty-state {
    text-align: center;
    padding: 40px 20px;
    color: var(--text-secondary);
  }

  .empty-message {
    font-size: 14px;
    margin-top: 10px;
    color: var(--text-tertiary);
  }

  .media-skeleton {
    aspect-ratio: 1;
    border-radius: 8px;
    animation: pulse 2s infinite ease-in-out;
  }

  .skeleton-box {
    background-color: var(--bg-secondary, #f7f9f9);
  }

  @keyframes pulse {
    0% {
      opacity: 0.6;
    }
    50% {
      opacity: 0.3;
    }
    100% {
      opacity: 0.6;
    }
  }

  @media (max-width: 768px) {
    .media-grid {
      grid-template-columns: repeat(2, 1fr);
    }
  }

  @media (max-width: 480px) {
    .media-grid {
      grid-template-columns: repeat(1, 1fr);
    }
  }
</style>
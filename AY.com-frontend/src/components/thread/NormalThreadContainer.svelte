<script lang="ts">
  import type { Thread, User } from "../../lib/interface/interfaces";
  import ThreadComponent from "./ThreadComponent.svelte";
  import ThreadSkeleton from "./ThreadSkeleton.svelte";
  import { navigate } from "svelte-routing";
  import { createEventDispatcher } from "svelte";

  const dispatch = createEventDispatcher();

  export let threads: Thread[] = [];
  export let user: User;
  export let loading: boolean = false;
  export let isUserCanEdit: boolean = false;
  export let mediaOnly: boolean = false;
  export let pinnedThread : Thread | null = null;
  export let mode: "normal" | "replies" = "normal";

  function handleThreadDeleted(event: CustomEvent) {
    const threadId = event.detail.threadId;
    threads = threads.filter(thread => thread.thread_id !== threadId);
  }

  function handlePinToggle(event: CustomEvent) {
    dispatch("pinToggle", event.detail);
  }
</script>

{#if mediaOnly}
  <div class="media-grid">
    {#if threads.length > 0}
      {#each threads as thread, index (index)}
        {#if thread.media && thread.media.length > 0}
          <div class="media-item" on:click={() => {navigate(`/threadReplies/${thread.thread_id}`);}} role="button" tabindex="0" on:keydown={()=>{}}>
            {#if thread.media[0].media_type === "image"}
              <!-- svelte-ignore a11y_img_redundant_alt -->
              <img src={thread.media[0].media_url} alt="Thread image" />
            {:else if thread.media[0].media_type === "video"}
              <div class="video-container">
                <!-- svelte-ignore element_invalid_self_closing_tag -->
                <video src={thread.media[0].media_url} muted />
                <div class="play-indicator">
                  <svg viewBox="0 0 24 24" aria-hidden="true">
                    <g><path d="M21 12L4 2v20l17-10z" fill="currentColor"></path></g>
                  </svg>
                </div>
              </div>
            {:else if thread.media[0].media_type === "gif"}
              <div class="gif-container">
                <img src={thread.media[0].media_url} alt="GIF" />
                <div class="gif-indicator">GIF</div>
              </div>
            {/if}
          </div>
        {/if}
      {/each}

      {#if loading}
        <div class="media-loading">
          <div class="loading-spinner"></div>
        </div>
      {/if}
    {:else if !loading}
      <div class="no-media">
        <p>No media content available.</p>
      </div>
    {/if}
  </div>
{:else}
  <div class="threads-container">
    {#if threads.length > 0}
      {#each threads as thread, index (index)}
        {#if mode === "normal"}
          {#if thread.parent_thread_id == null || thread.is_reposted}
            <ThreadComponent {thread} {user} {isUserCanEdit} on:threadDeleted={handleThreadDeleted} on:pinToggle={handlePinToggle} />
          {/if}
        {:else if mode === "replies"}
          {#if thread.parent_thread_id != null && !thread.is_reposted}
            <ThreadComponent {thread} {user} {isUserCanEdit} on:threadDeleted={handleThreadDeleted} on:pinToggle={handlePinToggle} />
          {/if}
        {/if}
      {/each}

      {#if loading}
        <div class="loading-container">
          <ThreadSkeleton />
          <ThreadSkeleton />
        </div>
      {/if}

      {#if threads.length > 0}
        <div class="end-message">
          <p>You're all caught up!</p>
        </div>
      {/if}
    {:else if !loading}
      <div class="no-threads">
        <p>No threads available.</p>
      </div>
    {/if}
  </div>
{/if}

<style>
  .threads-container {
    display: flex;
    flex-direction: column;
    width: 100%;
  }

  .loading-container {
    padding: 8px 0;
    animation: fadeIn 0.3s ease-in-out;
  }

  .end-message {
    text-align: center;
    padding: 20px;
    color: var(--text-secondary);
    font-size: 0.9em;
  }

  .no-threads, .no-media {
    text-align: center;
    padding: 40px 20px;
    color: var(--text-secondary);
  }

  .media-grid {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 4px;
    width: 100%;
  }

  .media-item {
    aspect-ratio: 1 / 1;
    overflow: hidden;
    position: relative;
    cursor: pointer;
  }

  .media-item img,
  .media-item video {
    width: 100%;
    height: 100%;
    object-fit: cover;
    transition: transform 0.3s ease;
  }

  .media-item:hover img,
  .media-item:hover video {
    transform: scale(1.05);
  }

  .play-indicator {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    background-color: rgba(0, 0, 0, 0.5);
    color: white;
    width: 40px;
    height: 40px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .play-indicator svg {
    width: 20px;
    height: 20px;
  }

  .gif-indicator {
    position: absolute;
    bottom: 8px;
    left: 8px;
    background-color: rgba(0, 0, 0, 0.6);
    color: white;
    font-size: 12px;
    font-weight: bold;
    padding: 2px 6px;
    border-radius: 4px;
  }

  .media-loading {
    grid-column: span 3;
    display: flex;
    justify-content: center;
    padding: 20px 0;
  }

  .loading-spinner {
    width: 30px;
    height: 30px;
    border: 3px solid var(--bg-secondary);
    border-top-color: var(--accent-color);
    border-radius: 50%;
    animation: spinner 0.8s linear infinite;
  }

  @keyframes spinner {
    to {
      transform: rotate(360deg);
    }
  }

  @keyframes fadeIn {
    from { opacity: 0; }
    to { opacity: 1; }
  }

  @media (max-width: 768px) {
    .media-grid {
      grid-template-columns: repeat(2, 1fr);
    }

    .media-loading {
      grid-column: span 2;
    }
  }

  @media (max-width: 480px) {
    .media-grid {
      grid-template-columns: repeat(1, 1fr);
    }

    .media-loading {
      grid-column: span 1;
    }
  }
</style>
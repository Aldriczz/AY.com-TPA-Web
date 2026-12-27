<script lang="ts">
  import type { Thread, User } from "../../lib/interface/interfaces";
  import ThreadComponent from "./ThreadComponent.svelte";
  import ThreadSkeleton from "./ThreadSkeleton.svelte";
  import { link } from "svelte-routing";
  import StateMessage from "../StateMessage.svelte";
  import { createEventDispatcher } from "svelte";

  const dispatch = createEventDispatcher();

  export let threads: Thread[] = [];
  export let user: User;
  export let loading: boolean = false;
  export let isUserCanEdit: boolean = false;
  export let mediaOnly: boolean = false;
  export let pinnedThread : Thread | null = null;
  export let mode: "normal" | "replies" = "normal";

  $: mediaThreads = (threads ?? []).filter(thread => thread.media && thread.media.length > 0);

  function handleThreadDeleted(event: CustomEvent) {
    const threadId = event.detail.threadId;
    threads = threads.filter(thread => thread.thread_id !== threadId);
  }

  function handlePinToggle(event: CustomEvent) {
    dispatch("pinToggle", event.detail);
  }
</script>

{#if mediaOnly}
  {#if mediaThreads.length > 0}
    <div class="media-grid">
      {#each mediaThreads as thread, index (index)}
        {@const media = thread.media?.[0]}
        {#if media}
          <a class="media-item" href="/threadReplies/{thread.thread_id}" use:link aria-label="Open post: {thread.content || "attachment"}">
            {#if media.media_type === "video"}
              <video src={media.media_url} muted></video>
              <span class="media-label">Video</span>
            {:else}
              <img src={media.media_url} alt="" />
              {#if media.media_type === "gif"}<span class="media-label">GIF</span>{/if}
            {/if}
          </a>
        {/if}
      {/each}
    </div>
  {:else if !loading}
    <StateMessage title="No media yet" text="Posts with pictures or videos appear here." />
  {/if}
  {#if loading}
    <p class="end">Loading media...</p>
  {/if}
{:else}
  <div class="stack">
    {#if threads?.length > 0}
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
        <ThreadSkeleton />
      {:else}
        <p class="end">That is everything for now.</p>
      {/if}
    {:else if !loading}
      <StateMessage title={mode === "replies" ? "No replies yet" : "No posts yet"} text={mode === "replies" ? "Replies to other posts appear here." : "New posts appear here."} />
    {/if}
  </div>
{/if}

<style>
  .media-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 190px), 1fr));
    gap: var(--s2);
  }

  .media-item {
    position: relative;
    border-radius: var(--r2);
    overflow: hidden;
  }

  .media-item:hover {
    opacity: 0.88;
  }

  img,
  video {
    width: 100%;
    aspect-ratio: 1;
    background: var(--border-color);
    object-fit: cover;
  }

  .media-label {
    position: absolute;
    bottom: var(--s2);
    left: var(--s2);
    padding: 2px 8px;
    border-radius: var(--r1);
    background: #0b0d10;
    color: #fff;
    font-weight: 600;
    font-size: var(--t-xs);
  }
</style>

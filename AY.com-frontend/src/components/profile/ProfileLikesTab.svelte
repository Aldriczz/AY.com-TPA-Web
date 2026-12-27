<script lang="ts">
  import { onMount } from "svelte";
  import type { Thread, User } from "../../lib/interface/interfaces";
  import { thread as threadAPI } from "../../lib/api/thread";
  import StateMessage from "../StateMessage.svelte";
  import ThreadSkeleton from "../thread/ThreadSkeleton.svelte";
  import ThreadComponent from "../thread/ThreadComponent.svelte";
  import { sortAndFormatDateThread } from "../../utils/helper";

  export let user: User;

  let likedThreads: Thread[] | undefined = undefined;
  let isLoading = true;
  let error = "";

  onMount(async () => {
    await fetchLikedThreads();
  });

  async function fetchLikedThreads() {
    try {
      isLoading = true;
      error = "";
      const response = await threadAPI.getLiketThreads(user.user_id);
      if (response.success) {
        if (response.data){
          likedThreads = sortAndFormatDateThread(response.data);
        }
      } else {
        error = "Failed to load liked posts. Please try again.";
      }
    } catch (err) {
      console.error("Error fetching liked posts:", err);
      error = "An error occurred while loading liked posts.";
    } finally {
      isLoading = false;
    }
  }
</script>

{#if isLoading}
  <p class="sr-only" role="status">Loading liked posts...</p>
  <div class="stack">
    {#each [0, 1, 2] as i (i)}
      <ThreadSkeleton compact={i > 0} />
    {/each}
  </div>
{:else if error}
  <StateMessage error title="Liked posts could not be loaded" text={error} action="Try again" on:action={fetchLikedThreads} />
{:else if likedThreads?.length}
  <div class="stack">
    {#each likedThreads as thread (thread.thread_id)}
      <ThreadComponent {thread} {user} />
    {/each}
  </div>
{:else}
  <StateMessage title="No liked posts yet" text="When you like a post, it shows up here." />
{/if}

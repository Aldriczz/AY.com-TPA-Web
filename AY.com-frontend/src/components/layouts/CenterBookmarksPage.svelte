<script lang="ts">
  import { onMount } from "svelte";
  import { thread } from "../../lib/api/thread";
  import type { Thread, User } from "../../lib/interface/interfaces";
  import ThreadComponent from "../thread/ThreadComponent.svelte";
  import { sortAndFormatDateThread } from "../../utils/helper";
  import ThreadSkeleton from "../thread/ThreadSkeleton.svelte";
  import Icon from "../Icon.svelte";
  import StateMessage from "../StateMessage.svelte";

  export let user: User;

  let bookmarkedThreads: Thread[] = [];
  let filteredThreads: Thread[] = [];
  let searchQuery: string = "";
  let isLoading = true;
  let failed = false;

  async function fetchBookmarkedThreads() {
    isLoading = true;
    failed = false;
    try {
      const response = await thread.getBookmarkThreads(user.user_id);
      failed = !response.success;
      if (response.success) {
        bookmarkedThreads = response.data as Thread[];

        if(bookmarkedThreads) {
          bookmarkedThreads = sortAndFormatDateThread(bookmarkedThreads);
          filteredThreads = [...bookmarkedThreads];
        }

      }
    } catch (error) {
      failed = true;
      console.error("Failed to fetch bookmarked threads:", error);
    } finally {
      isLoading = false;
    }
  }

  function handleBookmarkChange(event: CustomEvent) {
    const { threadId, isBookmarked } = event.detail;

    if (!isBookmarked) {
      bookmarkedThreads = bookmarkedThreads.filter(t => t.thread_id !== threadId);
      filterThreads();
    }
  }

  function filterThreads() {
    if (!searchQuery.trim()) {
      filteredThreads = [...bookmarkedThreads];
      return;
    }

    const query = searchQuery.toLowerCase().trim();
    filteredThreads = bookmarkedThreads.filter(thread => {
      return (
        (thread.content && thread.content.toLowerCase().includes(query)) ||
        (thread.user && thread.user.username && thread.user.username.toLowerCase().includes(query))
      );
    });
  }

  function handleSearch(event: Event) {
    searchQuery = (event.target as HTMLInputElement).value;
    filterThreads();
  }

  onMount(() => {
    fetchBookmarkedThreads();
  });
</script>

<main>
  <div class="page-head">
    <div class="page-title">
      <h1>Bookmarks</h1>
      {#if bookmarkedThreads?.length}
        <label class="search">
          <Icon name="search" size={18} />
          <span class="sr-only">Search bookmarks</span>
          <input type="text" class="input" placeholder="Search bookmarks" bind:value={searchQuery} on:input={handleSearch} />
        </label>
      {/if}
    </div>
  </div>

  {#if isLoading}
    <p class="sr-only" role="status">Loading bookmarks...</p>
    <div class="stack">
      <ThreadSkeleton />
      <ThreadSkeleton compact />
    </div>
  {:else if failed}
    <StateMessage error title="Bookmarks could not be loaded" text="They are still saved on your account." action="Try again" on:action={fetchBookmarkedThreads} />
  {:else if filteredThreads && filteredThreads.length > 0}
    <div class="stack">
      {#each filteredThreads as bookmarkedThread (bookmarkedThread.thread_id)}
        <ThreadComponent thread={bookmarkedThread} {user} on:bookmark={handleBookmarkChange} />
      {/each}
    </div>
  {:else if searchQuery && bookmarkedThreads.length > 0}
    <StateMessage title="No match" text={`No bookmark contains "${searchQuery}".`} />
  {:else}
    <StateMessage title="No bookmarks yet" text="Press Save under a post and it waits for you here." />
  {/if}
</main>

<style>
  .page-title {
    padding-bottom: var(--s2);
  }

  .search {
    max-width: 320px;
  }

  @media (max-width: 700px) {
    .search {
      flex: 1 0 100%;
      max-width: none;
    }
  }
</style>

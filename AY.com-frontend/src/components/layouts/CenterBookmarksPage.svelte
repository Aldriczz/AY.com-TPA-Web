<script lang="ts">
  import { onMount } from "svelte";
  import { thread } from "../../lib/api/thread";
  import type { Thread, User } from "../../lib/interface/interfaces";
  import ThreadComponent from "../thread/ThreadComponent.svelte";
  import { sortAndFormatDateThread } from "../../utils/helper";
    import ThreadSkeleton from "../thread/ThreadSkeleton.svelte";

  export let user: User;

  let bookmarkedThreads: Thread[] = [];
  let filteredThreads: Thread[] = [];
  let searchQuery: string = "";
  let isLoading = true;

  async function fetchBookmarkedThreads() {
    isLoading = true;
    try {
      const response = await thread.getBookmarkThreads(user.user_id);
      if (response.success) {
        bookmarkedThreads = response.data as Thread[];

        if(bookmarkedThreads) {
          bookmarkedThreads = sortAndFormatDateThread(bookmarkedThreads);
          filteredThreads = [...bookmarkedThreads];
        }

        console.log("Bookmarked threads fetched successfully:", bookmarkedThreads);
      }
    } catch (error) {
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

<main class="bookmarks-container">
  <div class="bookmarks-header">
    <h2>Bookmarks</h2>
    <div class="search-container">
      <input
        type="text"
        placeholder="Search Bookmarks"
        class="search-input"
        bind:value={searchQuery}
        on:input={handleSearch}
      />
    </div>
  </div>

  <div class="bookmarks-content">
    {#if isLoading}
      <div class="loading-threads">
        <ThreadSkeleton />
        <ThreadSkeleton />
      </div>
    {:else if filteredThreads && filteredThreads.length > 0}
      <div class="bookmarked-threads">
        {#each filteredThreads as bookmarkedThread (bookmarkedThread.thread_id)}
          <ThreadComponent
            thread={bookmarkedThread}
            {user}
            on:bookmark={handleBookmarkChange}
          />
        {/each}
      </div>
    {:else if searchQuery && bookmarkedThreads.length > 0}
      <div class="no-search-results">
        <p>No bookmarks found matching "{searchQuery}"</p>
      </div>
    {:else}
      <div class="no-bookmarks">
        <h3>Save Threads for later</h3>
        <p>Bookmark Threads to easily find them again in the future.</p>
      </div>
    {/if}
  </div>
</main>

<style>
  .bookmarks-container {
    width: 100%;
    max-width: 600px;
    margin: 0 auto;
    padding: 0;
    border-left: 1px solid var(--border-color);
    border-right: 1px solid var(--border-color);
  }

  .bookmarks-header {
    display: flex;
    flex-direction: column;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
    position: sticky;
    top: 0;
    background-color: var(--bg-primary);
    z-index: 10;
  }

  h2 {
    font-size: 20px;
    font-weight: 700;
    margin: 0 0 12px 0;
  }

  .search-container {
    margin-top: 10px;
  }

  .search-input {
    width: 100%;
    padding: 10px 16px;
    border-radius: 20px;
    border: 1px solid var(--border-color);
    background-color: var(--bg-secondary, #f7f9fa);
    color: var(--text-primary);
    font-size: 14px;
  }

  .search-input:focus {
    outline: none;
    border-color: var(--accent-color);
  }

  .loading-threads {
    padding-top: 20px;
  }

  .no-bookmarks {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    height: 300px;
    text-align: center;
    padding: 0 32px;
  }

  .no-bookmarks h3 {
    font-size: 24px;
    font-weight: 800;
    margin-bottom: 8px;
    color: var(--text-primary);
  }

  .no-bookmarks p {
    font-size: 15px;
    color: var(--text-secondary);
  }

  .no-search-results {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    height: 200px;
    text-align: center;
    padding: 0 32px;
    color: var(--text-secondary);
    font-size: 15px;
  }
</style>
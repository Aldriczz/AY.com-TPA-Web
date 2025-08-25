<script lang="ts">
  import { onMount } from "svelte";
  import type { Community } from "../../lib/interface/community";
  import type { User } from "../../lib/interface/interfaces";
  import { community } from "../../lib/api/community";
  import CommunityComponent from "./CommunityComponent.svelte";
  import CommunitySkeleton from "./CommunitySkeleton.svelte";

  export let user: User;
  export let listType: "joined" | "pending" | "available" = "available";
  export let searchQuery: string = "";
  export let category: string = "";

  let communities: Community[] = [];
  let page = 1;
  let pageSize = 25;
  let totalPages = 0;
  let loading = true;
  let error: string | null = null;
  let searchTimeout: ReturnType<typeof setTimeout> | null = null;
  let lastSearchQuery = "";
  let lastCategory = "";
  let lastListType = listType;

  async function fetchCommunities() {
    loading = true;
    error = null;

    try {
      let response;

      if (listType === "joined") {
        response = await community.getUserJoinedCommunities(page, pageSize);
      } else if (listType === "pending") {
        response = await community.getUserPendingRequests(page, pageSize);
      } else {
        response = await community.getAllCommunities(page, pageSize, category, searchQuery);
      }

      if (response.success && response.data) {
        communities = response.data.communities || [];
        totalPages = response.data.total_pages || 1;
      } else {
        error = response.message || "Failed to fetch communities";
        communities = [];
      }
    } catch (err) {
      error = err instanceof Error ? err.message : "An error occurred";
      communities = [];
    } finally {
      loading = false;
    }
  }

  function changePage(newPage: number) {
    if (newPage < 1 || newPage > totalPages || newPage === page) return;
    page = newPage;
    fetchCommunities();
  }

  function changePageSize(newSize: number) {
    if (pageSize === newSize) return;
    pageSize = newSize;
    page = 1;
    fetchCommunities();
  }

  function handleSearchUpdate() {
    if (searchTimeout) clearTimeout(searchTimeout);

    searchTimeout = setTimeout(() => {
      if (searchQuery !== lastSearchQuery || category !== lastCategory || listType !== lastListType) {
        page = 1;
        lastSearchQuery = searchQuery;
        lastCategory = category;
        // eslint-disable-next-line svelte/infinite-reactive-loop
        lastListType = listType;
        fetchCommunities();
      }
    }, 500);
  }

  onMount(() => {
    lastSearchQuery = searchQuery;
    lastCategory = category;
    lastListType = listType;
    fetchCommunities();
  });

  $: if (searchQuery !== undefined || category !== undefined) {
    handleSearchUpdate();
  }

  $: if (listType !== undefined && listType !== lastListType) {
    // eslint-disable-next-line svelte/infinite-reactive-loop
    handleSearchUpdate();
  }
</script>

<div class="communities-container">
  <div class="page-size-selector">
    <span>Show:</span>
    <div class="page-size-buttons">
      <button
        type="button"
        class={pageSize === 25 ? "active" : ""}
        on:click={() => changePageSize(25)}
      >
        25
      </button>
      <button
        type="button"
        class={pageSize === 30 ? "active" : ""}
        on:click={() => changePageSize(30)}
      >
        30
      </button>
      <button
        type="button"
        class={pageSize === 35 ? "active" : ""}
        on:click={() => changePageSize(35)}
      >
        35
      </button>
    </div>
  </div>

  {#if loading}
    <div class="communities-list">
      {#each Array(3) as ind, i (i)}
      <div id={ind}></div>
        <CommunitySkeleton />
      {/each}
    </div>
  {:else if error}
    <div class="error-container">
      <p>{error}</p>
      <button type="button" class="retry-button" on:click={fetchCommunities}>Retry</button>
    </div>
  {:else if communities.length === 0}
    <div class="empty-container">
      <p>
        {#if listType === "joined"}
          You haven't joined any communities yet.
        {:else if listType === "pending"}
          You don't have any pending join requests.
        {:else}
          No communities found.
        {/if}
      </p>
    </div>
  {:else}
    <div class="communities-list">
      {#each communities as communityData, i (i)}
        <CommunityComponent {communityData} />
      {/each}
    </div>

    <div class="pagination">
      <button
        type="button"
        disabled={page === 1}
        on:click={() => changePage(page - 1)}
        class="pagination-button"
      >
        &lt; Prev
      </button>

      <button
        type="button"
        disabled={page === totalPages || totalPages === 0}
        on:click={() => changePage(page + 1)}
        class="pagination-button"
      >
        Next &gt;
      </button>
    </div>
  {/if}
</div>

<style>
  .communities-container {
    display: flex;
    flex-direction: column;
    width: 100%;
  }

  .page-size-selector {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
    gap: 8px;
  }

  .page-size-selector span {
    color: var(--text-secondary);
    font-size: 14px;
  }

  .page-size-buttons {
    display: flex;
    gap: 4px;
  }

  .page-size-buttons button {
    border: 1px solid var(--border-color);
    background-color: transparent;
    color: var(--text-primary);
    padding: 4px 8px;
    border-radius: 4px;
    cursor: pointer;
    font-size: 14px;
    transition: background-color 0.2s;
  }

  .page-size-buttons button:hover {
    background-color: var(--bg-secondary);
  }

  .page-size-buttons button.active {
    background-color: var(--accent-color);
    color: white;
    border-color: var(--accent-color);
  }

  .communities-list {
    display: flex;
    flex-direction: column;
    width: 100%;
  }

  .error-container, .empty-container {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 48px 16px;
    text-align: center;
    color: var(--text-secondary);
  }

  .retry-button {
    margin-top: 16px;
    padding: 8px 16px;
    background-color: var(--accent-color);
    color: white;
    border: none;
    border-radius: 9999px;
    cursor: pointer;
    font-weight: 600;
    transition: background-color 0.2s;
  }

  .retry-button:hover {
    background-color: var(--accent-hover);
  }

  .pagination {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 16px;
    border-top: 1px solid var(--border-color);
    margin-top: auto;
  }

  .pagination-button {
    background-color: var(--bg-secondary);
    border: 1px solid var(--border-color);
    color: var(--text-primary);
    padding: 8px 16px;
    border-radius: 9999px;
    cursor: pointer;
    transition: background-color 0.2s;
    font-weight: 500;
  }

  .pagination-button:hover:not(:disabled) {
    background-color: var(--bg-tertiary);
  }

  .pagination-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .pagination-info {
    font-size: 14px;
    color: var(--text-secondary);
  }
</style>
<script lang="ts">
  import { onMount } from "svelte";
  import type { Community } from "../../lib/interface/community";
  import type { User } from "../../lib/interface/interfaces";
  import { community } from "../../lib/api/community";
  import CommunityComponent from "./CommunityComponent.svelte";
  import CommunitySkeleton from "./CommunitySkeleton.svelte";
  import StateMessage from "../StateMessage.svelte";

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

{#if loading}
  <p class="sr-only" role="status">Loading communities...</p>
  <ul class="sheet list" aria-hidden="true">
    {#each [0, 1, 2] as i (i)}
      <CommunitySkeleton />
    {/each}
  </ul>
{:else if error}
  <StateMessage error title="Communities could not be loaded" text={error} action="Try again" on:action={fetchCommunities} />
{:else if communities.length === 0}
  {#if listType === "joined"}
    <StateMessage title="You are in no community yet" text="Ask to join one from the list of all communities. A moderator answers the request." />
  {:else if listType === "pending"}
    <StateMessage title="No open requests" text="A request to join waits here until a moderator answers it." />
  {:else}
    <StateMessage title="No community found" text="Try another word or another category." />
  {/if}
{:else}
  <ul class="sheet list">
    {#each communities as communityData, i (i)}
      <CommunityComponent {communityData} />
    {/each}
  </ul>

  {#if totalPages > 1}
    <div class="pager">
      <button type="button" class="btn small" disabled={page === 1} on:click={() => changePage(page - 1)}>Previous</button>
      <span>Page {page} of {totalPages}</span>
      <button type="button" class="btn small" disabled={page === totalPages} on:click={() => changePage(page + 1)}>Next</button>
    </div>
  {/if}

  <div class="page-size">
    <span>Per page</span>
    {#each [25, 30, 35] as size (size)}
      <button type="button" class:active={pageSize === size} aria-pressed={pageSize === size} on:click={() => changePageSize(size)}>{size}</button>
    {/each}
  </div>
{/if}

<style>
  .list > :global(li + li) {
    border-top: 1px solid var(--border-color);
  }

  .page-size {
    margin-top: var(--s2);
  }
</style>

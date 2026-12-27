<script lang="ts">
  import { onMount } from "svelte";
  import type { Category, User } from "../../lib/interface/interfaces";
  import CommunityContainer from "../community/CommunityContainer.svelte";
  import { community } from "../../lib/api/community";
  import { link } from "svelte-routing";
  import Icon from "../Icon.svelte";

  export let user: User;

  let activeTab: "joined" | "pending" | "available" = "joined";
  let searchQuery = "";
  let categories: Category[] = [];
  let selectedCategory = "";

  let searchTimeout: ReturnType<typeof setTimeout> | null = null;
  let effectiveSearchQuery = "";
  let effectiveCategory = "";

  function switchTab(tab: "joined" | "pending" | "available") {
    if (activeTab !== tab) {
      activeTab = tab;

      if (tab !== "available") {
        searchQuery = "";
        selectedCategory = "";
        effectiveSearchQuery = "";
        effectiveCategory = "";
      }
    }
  }

  function handleSearch(event: Event) {
    const input = event.target as HTMLInputElement;
    searchQuery = input.value;

    if (searchTimeout) clearTimeout(searchTimeout);
    searchTimeout = setTimeout(() => {
      effectiveSearchQuery = searchQuery;
    }, 300);
  }

  function handleCategoryChange(event: Event) {
    const select = event.target as HTMLSelectElement;
    selectedCategory = select.value;
    effectiveCategory = selectedCategory;
  }


  async function fetchCategories() {
    try {
      const response = await community.getAllCategories();
      if (response.success) {
        categories = response.data.categories;
      }
    } catch (error) {
      console.error("Failed to fetch categories:", error);
    }
  }

  onMount(() => {
    fetchCategories();
  });
</script>

<main>
  <div class="page-head">
    <div class="page-title">
      <h1>Communities</h1>
      <a class="btn primary" href="/createCommunity" use:link>Start a community</a>
    </div>
    <div class="tabs">
      <button type="button" class="tab" class:active={activeTab === "joined"} aria-pressed={activeTab === "joined"} on:click={() => switchTab("joined")}>Yours</button>
      <button type="button" class="tab" class:active={activeTab === "pending"} aria-pressed={activeTab === "pending"} on:click={() => switchTab("pending")}>Requests</button>
      <button type="button" class="tab" class:active={activeTab === "available"} aria-pressed={activeTab === "available"} on:click={() => switchTab("available")}>All communities</button>
    </div>
  </div>

  {#if activeTab === "joined"}
    <CommunityContainer {user} listType="joined" />
  {:else if activeTab === "pending"}
    <CommunityContainer {user} listType="pending" />
  {:else}
    <div class="filter">
      <label class="search">
        <Icon name="search" size={18} />
        <span class="sr-only">Search communities</span>
        <input type="text" class="input" placeholder="Search communities" value={searchQuery} on:input={handleSearch} />
      </label>
      <select class="input" aria-label="Category" on:change={handleCategoryChange} value={selectedCategory}>
        <option value="">All categories</option>
        {#each categories || [] as category, index (index)}
          <option value={category.category_id}>{category.category_name}</option>
        {/each}
      </select>
    </div>
    <CommunityContainer {user} listType="available" searchQuery={effectiveSearchQuery} category={effectiveCategory} />
  {/if}
</main>

<style>
  .filter {
    display: flex;
    flex-wrap: wrap;
    gap: var(--s2);
    margin-bottom: var(--s3);
  }

  .filter .search {
    flex: 1 1 260px;
  }

  .filter select {
    flex: 1 1 170px;
  }
</style>

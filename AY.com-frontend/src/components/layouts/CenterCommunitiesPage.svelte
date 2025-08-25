<script lang="ts">
  import { onMount } from "svelte";
  import type { Category, User } from "../../lib/interface/interfaces";
  import CommunityContainer from "../community/CommunityContainer.svelte";
  import { community } from "../../lib/api/community";
  import { navigate } from "svelte-routing";

  export let user: User;

  let activeTab: "joined" | "pending" | "available" = "joined";
  let searchQuery = "";
  let categories: Category[] = [];
  let selectedCategory = "";
  let isSearchFocused = false;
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

  function navigateToCreateCommunity() {
    navigate("/createCommunity");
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

<main class="communities-container">
  <header class="page-header">
    <h1>Communities</h1>
    <button type="button" class="create-button" on:click={navigateToCreateCommunity}>
      Create Community
    </button>
  </header>

  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="tab-header">
    <!-- svelte-ignore a11y_click_events_have_key_events -->
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div
      class="tab {activeTab === "joined" ? "active" : ""}"
      on:click={() => switchTab("joined")}
    >
      My Communities
    </div>
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <!-- svelte-ignore a11y_click_events_have_key_events -->
    <div
      class="tab {activeTab === "pending" ? "active" : ""}"
      on:click={() => switchTab("pending")}
    >
      Pending Requests
    </div>
    <!-- svelte-ignore a11y_click_events_have_key_events -->
    <div
      class="tab {activeTab === "available" ? "active" : ""}"
      on:click={() => switchTab("available")}
    >
      Discover
    </div>
  </div>

    <div class="search-filter-container">
      <div class="search-container" class:focused={isSearchFocused}>
        <svg viewBox="0 0 24 24" aria-hidden="true" class="search-icon">
          <g><path d="M10.25 3.75c-3.59 0-6.5 2.91-6.5 6.5s2.91 6.5 6.5 6.5c1.795 0 3.419-.726 4.596-1.904 1.178-1.177 1.904-2.801 1.904-4.596 0-3.59-2.91-6.5-6.5-6.5zm-8.5 6.5c0-4.694 3.806-8.5 8.5-8.5s8.5 3.806 8.5 8.5c0 1.986-.682 3.815-1.824 5.262l4.781 4.781-1.414 1.414-4.781-4.781c-1.447 1.142-3.276 1.824-5.262 1.824-4.694 0-8.5-3.806-8.5-8.5z" fill="currentColor"></path></g>
        </svg>
        <input
          type="text"
          placeholder="Search communities"
          value={searchQuery}
          on:input={handleSearch}
          on:focus={() => isSearchFocused = true}
          on:blur={() => isSearchFocused = false}
        />
      </div>

      <div class="filter-container">
        <select on:change={handleCategoryChange} value={selectedCategory}>
          <option value="">All Categories</option>
          {#each categories as category, index (index)}
            <option value={category.category_id}>{category.category_name}</option>
          {/each}
        </select>
      </div>
    </div>

  <div class="content-container">
    {#if activeTab === "joined"}
      <CommunityContainer {user} listType="joined" />
    {:else if activeTab === "pending"}
      <CommunityContainer {user} listType="pending" />
    {:else}
      <CommunityContainer
        {user}
        listType="available"
        searchQuery={effectiveSearchQuery}
        category={effectiveCategory}
      />
    {/if}
  </div>
</main>

<style>
  .communities-container {
    width: 100%;
    display: flex;
    flex-direction: column;
  }

  .page-header {
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .page-header h1 {
    font-size: 20px;
    font-weight: 800;
    margin: 0;
  }

  .create-button {
    padding: 8px 16px;
    background-color: var(--primary-color);
    color: var(--text-on-primary);
    border: none;
    border-radius: 4px;
    font-size: 14px;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .create-button:hover {
    background-color: var(--primary-hover-color);
  }

  .tab-header {
    display: flex;
    border-bottom: 1px solid var(--border-color);
    position: sticky;
    top: 0;
    background-color: var(--bg-primary);
    z-index: 10;
  }

  .tab {
    flex: 1;
    text-align: center;
    padding: 16px 0;
    font-weight: bold;
    cursor: pointer;
    transition: background-color 0.2s;
    position: relative;
  }

  .tab:hover {
    background-color: var(--hover-color);
  }

  .tab.active::after {
    content: "";
    position: absolute;
    bottom: 0;
    left: 50%;
    transform: translateX(-50%);
    width: 70px;
    height: 4px;
    background-color: var(--primary-color);
    border-radius: 2px;
  }

  .search-filter-container {
    display: flex;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
    gap: 12px;
    flex-wrap: wrap;
  }

  .search-container {
    position: relative;
    flex: 1;
    min-width: 200px;
  }

  .search-icon {
    position: absolute;
    left: 12px;
    top: 50%;
    transform: translateY(-50%);
    width: 18px;
    height: 18px;
    fill: var(--text-secondary);
  }

  .search-container input {
    background-color: var(--bg-secondary);
    border: 1px solid transparent;
    border-radius: 9999px;
    width: 100%;
    padding: 12px 12px 12px 40px;
    font-size: 15px;
    color: var(--text-primary);
    outline: none;
    transition: border-color 0.2s;
  }

  .search-container.focused input {
    border-color: var(--accent-color);
    background-color: var(--bg-primary);
  }

  .search-container input::placeholder {
    color: var(--text-secondary);
  }

  .filter-container {
    display: flex;
    align-items: center;
  }

  .filter-container select {
    padding: 8px 12px;
    background-color: var(--bg-secondary);
    border: 1px solid var(--border-color);
    border-radius: 4px;
    color: var(--text-primary);
    font-size: 14px;
    outline: none;
    transition: border-color 0.2s;
    cursor: pointer;
  }

  .filter-container select:focus {
    border-color: var(--accent-color);
  }

  .filter-container select option {
    background-color: var(--bg-primary);
  }

  .content-container {
    flex: 1;
    display: flex;
    flex-direction: column;
  }

  @media (max-width: 768px) {
    .search-filter-container {
      flex-direction: column;
    }

    .search-container, .filter-container {
      width: 100%;
    }
  }
</style>
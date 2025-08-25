<script lang="ts">
  import type { User } from "../lib/interface/interfaces";
  import AdminUserManagement from "../components/admin/AdminUserManagement.svelte";
  import AdminCommunityRequests from "../components/admin/AdminCommunityRequests.svelte";
  import AdminPremiumRequests from "../components/admin/AdminPremiumRequests.svelte";
  import AdminReportRequests from "../components/admin/AdminReportRequests.svelte";
  import AdminThreadCategories from "../components/admin/AdminThreadCategories.svelte";
  import AdminCommunityCategories from "../components/admin/AdminCommunityCategories.svelte";
    import { navigate } from "svelte-routing";

  export let user: User | null = null;

  let activeTab: "users" | "newsletters" | "communities" | "premium" | "reports" | "threadCategories" | "communityCategories" = "users";

  function switchTab(tab: "users" | "newsletters" | "communities" | "premium" | "reports" | "threadCategories" | "communityCategories") {
    activeTab = tab;
  }
</script>

<div class="admin-page">
  <button type="button" class="back-button" on:click={()=>{navigate("/");}}>←</button>
  <h1 class="admin-title">Admin Dashboard</h1>

  <div class="admin-tabs">
    <button
      type="button"
      class="tab-button {activeTab === "users" ? "active" : ""}"
      on:click={() => switchTab("users")}
      aria-selected={activeTab === "users"}
    >
      <span class="tab-text">Users</span>
      {#if activeTab === "users"}
        <div class="active-indicator"></div>
      {/if}
    </button>

    <button
      type="button"
      class="tab-button {activeTab === "newsletters" ? "active" : ""}"
      on:click={() => switchTab("newsletters")}
      aria-selected={activeTab === "newsletters"}
    >
      <span class="tab-text">Newsletters</span>
      {#if activeTab === "newsletters"}
        <div class="active-indicator"></div>
      {/if}
    </button>

    <button
      type="button"
      class="tab-button {activeTab === "communities" ? "active" : ""}"
      on:click={() => switchTab("communities")}
      aria-selected={activeTab === "communities"}
    >
      <span class="tab-text">Community Requests</span>
      {#if activeTab === "communities"}
        <div class="active-indicator"></div>
      {/if}
    </button>

    <button
      type="button"
      class="tab-button {activeTab === "premium" ? "active" : ""}"
      on:click={() => switchTab("premium")}
      aria-selected={activeTab === "premium"}
    >
      <span class="tab-text">Premium Requests</span>
      {#if activeTab === "premium"}
        <div class="active-indicator"></div>
      {/if}
    </button>

    <button
      type="button"
      class="tab-button {activeTab === "reports" ? "active" : ""}"
      on:click={() => switchTab("reports")}
      aria-selected={activeTab === "reports"}
    >
      <span class="tab-text">Reports</span>
      {#if activeTab === "reports"}
        <div class="active-indicator"></div>
      {/if}
    </button>

    <button
      type="button"
      class="tab-button {activeTab === "threadCategories" ? "active" : ""}"
      on:click={() => switchTab("threadCategories")}
      aria-selected={activeTab === "threadCategories"}
    >
      <span class="tab-text">Thread Categories</span>
      {#if activeTab === "threadCategories"}
        <div class="active-indicator"></div>
      {/if}
    </button>

    <button
      type="button"
      class="tab-button {activeTab === "communityCategories" ? "active" : ""}"
      on:click={() => switchTab("communityCategories")}
      aria-selected={activeTab === "communityCategories"}
    >
      <span class="tab-text">Community Categories</span>
      {#if activeTab === "communityCategories"}
        <div class="active-indicator"></div>
      {/if}
    </button>
  </div>

  <div class="tab-content">
    {#if activeTab === "users" && user}
      <AdminUserManagement {user} />
    {:else if activeTab === "communities" && user}
      <AdminCommunityRequests />
    {:else if activeTab === "premium" && user}
      <AdminPremiumRequests />
    {:else if activeTab === "reports" && user}
      <AdminReportRequests />
    {:else if activeTab === "threadCategories" && user}
      <AdminThreadCategories {user} />
    {:else if activeTab === "communityCategories" && user}
      <AdminCommunityCategories />
    {/if}
  </div>
</div>

<style>
  .admin-page {
    width: 100%;
    max-width: 1200px;
    margin: 0 auto;
    padding: 20px;
  }

  .admin-title {
    font-size: 24px;
    font-weight: bold;
    margin-bottom: 20px;
    color: var(--text-primary);
    text-align: center;
  }

  .admin-tabs {
    display: flex;
    overflow-x: auto;
    border-bottom: 1px solid var(--border-color);
    margin-bottom: 20px;
    background-color: var(--bg-primary);
    position: sticky;
    top: 0;
    z-index: 10;
    gap: 4px;
    scroll-behavior: smooth;
    -webkit-overflow-scrolling: touch;
    scrollbar-width: thin;
    overflow-y: hidden;
  }

  .admin-tabs::-webkit-scrollbar {
    height: 3px;
  }

  .admin-tabs::-webkit-scrollbar-track {
    background: var(--bg-secondary);
  }

  .admin-tabs::-webkit-scrollbar-thumb {
    background-color: var(--accent-color);
    border-radius: 20px;
  }

  .tab-button {
    padding: 15px 20px;
    background: transparent;
    border: none;
    font-size: 14px;
    font-weight: 600;
    color: var(--text-secondary);
    cursor: pointer;
    transition: all 0.3s;
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: center;
    white-space: nowrap;
    border-radius: 8px 8px 0 0;
    flex-shrink: 0;
    margin-bottom: -1px;
  }

  .tab-text {
    position: relative;
    z-index: 2;
  }

  .tab-button.active {
    color: var(--accent-color);
    background-color: rgba(var(--accent-color-rgb), 0.05);
  }

  .back-button {
    background: none;
    border: none;
    font-size: 20px;
    color: var(--text-primary);
    cursor: pointer;
    padding: 8px;
    border-radius: 50%;
    margin-right: 16px;
  }

  .back-button:hover {
    background-color: var(--bg-hover);
  }

  .active-indicator {
    position: absolute;
    bottom: 0;
    width: 80%;
    height: 3px;
    background-color: var(--accent-color);
    border-radius: 4px 4px 0 0;
    transition: all 0.3s ease;
  }

  .tab-button:hover:not(.active) {
    color: var(--text-primary);
    background-color: var(--bg-secondary);
  }

  .tab-content {
    background-color: var(--bg-primary);
    border-radius: 8px;
    padding: 20px;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
    min-height: 500px;
  }

  /* Responsive styles for tablet */
  @media (max-width: 1024px) {
    .admin-page {
      padding: 15px;
    }

    .tab-button {
      padding: 12px 15px;
      font-size: 13px;
    }

    .tab-content {
      padding: 15px;
    }
  }

  /* Responsive styles for mobile devices */
  @media (max-width: 768px) {
    .admin-page {
      padding: 10px;
    }

    .admin-title {
      font-size: 20px;
      margin-bottom: 15px;
    }

    .admin-tabs {
      padding-bottom: 4px;
    }

    .tab-button {
      padding: 10px;
      font-size: 12px;
      flex-basis: auto;
    }

    .tab-content {
      padding: 12px;
      border-radius: 6px;
    }
  }

  /* Very small screens */
  @media (max-width: 480px) {
    .admin-page {
      padding: 8px;
    }

    .admin-tabs {
      justify-content: flex-start;
    }

    .tab-button {
      padding: 8px 6px;
      font-size: 11px;
    }

    .tab-content {
      padding: 10px;
    }
  }
</style>
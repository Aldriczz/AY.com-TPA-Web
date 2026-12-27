<script lang="ts">
  import type { User } from "../lib/interface/interfaces";
  import AdminUserManagement from "../components/admin/AdminUserManagement.svelte";
  import AdminCommunityRequests from "../components/admin/AdminCommunityRequests.svelte";
  import AdminPremiumRequests from "../components/admin/AdminPremiumRequests.svelte";
  import AdminReportRequests from "../components/admin/AdminReportRequests.svelte";
  import AdminThreadCategories from "../components/admin/AdminThreadCategories.svelte";
  import AdminCommunityCategories from "../components/admin/AdminCommunityCategories.svelte";
  import SideLayout from "../components/layouts/SideLayout.svelte";

  export let user: User | null = null;

  type Tab = "users" | "communities" | "premium" | "reports" | "threadCategories" | "communityCategories";
  const tabs: { id: Tab; label: string }[] = [
    { id: "users", label: "Users" },
    { id: "communities", label: "Community requests" },
    { id: "premium", label: "Premium requests" },
    { id: "reports", label: "Reports" },
    { id: "threadCategories", label: "Thread categories" },
    { id: "communityCategories", label: "Community categories" },
  ];
  let activeTab: Tab = "users";

  function switchTab(tab: Tab) {
    activeTab = tab;
  }
</script>

{#if user}
  <SideLayout {user} currentPath="/admin" rightSideActive={false}>
    <main>
      <div class="page-head">
        <div class="page-title">
          <h1>Admin</h1>
        </div>
        <div class="tabs">
          {#each tabs as tab (tab.id)}
            <button type="button" class="tab" class:active={activeTab === tab.id} aria-pressed={activeTab === tab.id} on:click={() => switchTab(tab.id)}>{tab.label}</button>
          {/each}
        </div>
      </div>

      {#if activeTab === "users"}
        <AdminUserManagement {user} />
      {:else if activeTab === "communities"}
        <AdminCommunityRequests />
      {:else if activeTab === "premium"}
        <AdminPremiumRequests />
      {:else if activeTab === "reports"}
        <AdminReportRequests />
      {:else if activeTab === "threadCategories"}
        <AdminThreadCategories {user} />
      {:else}
        <AdminCommunityCategories />
      {/if}
    </main>
  </SideLayout>
{/if}

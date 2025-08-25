<script lang="ts">
  import { onMount } from "svelte";
  import type { CommunityMember } from "../../lib/interface/interfaces";
  import { community as communityAPI } from "../../lib/api/community";
  import { navigate } from "svelte-routing";

  export let visible: boolean = false;
  export let onClose: () => void;
  export let communityId: string;
  export let isOwner: boolean = false;
  export let isModerator: boolean = false;
  export let currentUserId: string;

  let activeTab: "members" | "moderators" = "members";
  let members: CommunityMember[] = [];
  let moderators: CommunityMember[] = [];
  let loading = true;
  let searchTerm = "";

  let currentPage = 1;
  let itemsPerPage = 25;
  let totalMembers = 0;
  let totalModerators = 0;

  $: filteredMembers = members.filter(member =>
    member.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
    member.username.toLowerCase().includes(searchTerm.toLowerCase())
  );

  $: filteredModerators = moderators.filter(mod =>
    mod.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
    mod.username.toLowerCase().includes(searchTerm.toLowerCase())
  );

  $: paginatedMembers = filteredMembers.slice(
    (currentPage - 1) * itemsPerPage,
    currentPage * itemsPerPage
  );

  $: paginatedModerators = filteredModerators.slice(
    (currentPage - 1) * itemsPerPage,
    currentPage * itemsPerPage
  );

  $: totalPages = Math.ceil(
    (activeTab === "members" ? filteredMembers.length : filteredModerators.length) / itemsPerPage
  );

  async function fetchMembers() {
    try {
      loading = true;
      const response = await communityAPI.getCommunityMembersByRole(
        communityId,
        "member",
        currentPage,
        itemsPerPage,
        searchTerm
      );
      if (response.success) {
        members = response.data.members;
        totalMembers = response.data.total;
      }

      const responseModerators = await communityAPI.getCommunityMembersByRole(
        communityId,
        "moderator",
        currentPage,
        itemsPerPage,
        searchTerm
      );
      console.log(responseModerators);

      if (responseModerators.success) {
        moderators = responseModerators.data.members;
        totalModerators = responseModerators.data.total;
      }

    } catch (error) {
      console.error("Failed to fetch community members:", error);
    } finally {
      loading = false;
    }
  }

  async function promoteMember(userId: string) {
    try {
      const response = await communityAPI.promoteToModerator(communityId, userId);
      if (response.success) {
        const member = members.find(m => m.user_id === userId);
        if (member) {
          members = members.filter(m => m.user_id !== userId);
          moderators = [...moderators, member];
        }
      }
    } catch (error) {
      console.error("Failed to promote member:", error);
    }
  }

  async function demoteModerator(userId: string) {
    try {
      const response = await communityAPI.demoteToMember(communityId, userId);
      if (response.success) {
        const moderator = moderators.find(m => m.user_id === userId);
        if (moderator) {
          moderators = moderators.filter(m => m.user_id !== userId);
          members = [...members, moderator];
        }
      }
    } catch (error) {
      console.error("Failed to demote moderator:", error);
    }
  }

  $: {
    if (visible) {
      fetchMembers();
    }
  }

  function changePage(newPage: number) {
    if (newPage < 1 || (totalPages > 0 && newPage > totalPages)) return;
    currentPage = newPage;
  }

  function navigateToProfile(userId: string) {
    navigate(`/profile/${userId}`);
  }

  function setItemsPerPage(count: number) {
    itemsPerPage = count;
    currentPage = 1;
    fetchMembers();
  }

  function switchTab(tab: "members" | "moderators") {
    activeTab = tab;
    currentPage = 1;
    fetchMembers();
  }

  function handleSearch() {
    currentPage = 1;
    fetchMembers();
  }

  onMount(() => {
    fetchMembers();
  });
</script>

{#if visible}
<div class="modal-overlay" on:click|self={onClose}>
  <div class="modal-container">
    <div class="modal-header">
      <h2>Community Members</h2>
      <button type="button" class="modal-close-button" on:click={onClose}>×</button>
    </div>

    <div class="tabs-header">
      <div
        class="tab {activeTab === "members" ? "active" : ""}"
        on:click={() => switchTab("members")}
      >
        Members ({totalMembers})
      </div>
      <div
        class="tab {activeTab === "moderators" ? "active" : ""}"
        on:click={() => switchTab("moderators")}
      >
        Moderators ({totalModerators})
      </div>
    </div>

    <div class="search-and-filter">
      <div class="search-container">
        <svg viewBox="0 0 24 24" aria-hidden="true" class="search-icon">
          <g><path d="M10.25 3.75c-3.59 0-6.5 2.91-6.5 6.5s2.91 6.5 6.5 6.5c1.795 0 3.419-.726 4.596-1.904 1.178-1.177 1.904-2.801 1.904-4.596 0-3.59-2.91-6.5-6.5-6.5zm-8.5 6.5c0-4.694 3.806-8.5 8.5-8.5s8.5 3.806 8.5 8.5c0 1.986-.682 3.815-1.824 5.262l4.781 4.781-1.414 1.414-4.781-4.781c-1.447 1.142-3.276 1.824-5.262 1.824-4.694 0-8.5-3.806-8.5-8.5z"></path></g>
        </svg>
        <input
          type="text"
          placeholder="Search members"
          bind:value={searchTerm}
          on:input={handleSearch}
        />
      </div>

      <div class="pagination-options">
        <span>Show:</span>
        <select on:change={e => setItemsPerPage(parseInt(e.target.value))}>
          <option value="25" selected={itemsPerPage === 25}>25</option>
          <option value="30" selected={itemsPerPage === 30}>30</option>
          <option value="35" selected={itemsPerPage === 35}>35</option>
        </select>
      </div>
    </div>

    <div class="modal-body">
      {#if loading}
        <div class="loading">Loading members...</div>
      {:else}
        {#if activeTab === "members"}
          <div class="members-list">
            {#if paginatedMembers.length === 0}
              <div class="no-results">No members found.</div>
            {:else}
              {#each paginatedMembers as member, index (index)}
                <div class="member-item" on:click={() => navigateToProfile(member.user_id)}>
                  <div class="member-avatar">
                    {#if member.profile_picture_url}
                      <img src={member.profile_picture_url} alt={member.name} />
                    {:else}
                      <div class="avatar-text">{member.name[0].toUpperCase()}</div>
                    {/if}
                  </div>
                  <div class="member-info">
                    <div class="member-name">
                      {member.name}
                      {#if member.is_verified}
                        <span class="verified-badge">✓</span>
                      {/if}
                    </div>
                    <div class="member-username">@{member.username}</div>
                  </div>
                  {#if (isModerator || isOwner) && member.user_id !== currentUserId}
                    <button
                      class="action-button promote"
                      on:click|stopPropagation={() => promoteMember(member.user_id)}
                    >
                      Promote to Mod
                    </button>
                  {/if}
                </div>
              {/each}
            {/if}
          </div>
        {:else}
          <div class="members-list">
            {#if paginatedModerators.length === 0}
              <div class="no-results">No moderators found.</div>
            {:else}
              {#each paginatedModerators as moderator, index (index)}
                <div class="member-item" on:click={() => navigateToProfile(moderator.user_id)}>
                  <div class="member-avatar">
                    {#if moderator.profile_picture_url}
                      <img src={moderator.profile_picture_url} alt={moderator.name} />
                    {:else}
                      <div class="avatar-text">{moderator.name[0].toUpperCase()}</div>
                    {/if}
                  </div>
                  <div class="member-info">
                    <div class="member-name">
                      {moderator.name}
                      {#if moderator.is_verified}
                        <span class="verified-badge">✓</span>
                      {/if}
                    </div>
                    <div class="member-username">@{moderator.username}</div>
                  </div>
                  {#if (isModerator || isOwner) && moderator.user_id !== currentUserId}
                    <button
                    type="button"
                      class="action-button demote"
                      on:click|stopPropagation={() => demoteModerator(moderator.user_id)}
                    >
                      Demote
                    </button>
                  {/if}
                </div>
              {/each}
            {/if}
          </div>
        {/if}
      {/if}
    </div>

    <div class="pagination-controls">
      <button
        class="pagination-button"
        disabled={currentPage === 1}
        on:click={() => changePage(1)}
      >
        First
      </button>
      <button
        class="pagination-button"
        disabled={currentPage === 1}
        on:click={() => changePage(currentPage - 1)}
      >
        Prev
      </button>
      <span class="page-info">Page {currentPage} of {totalPages || 1}</span>
      <button
        class="pagination-button"
        disabled={currentPage === totalPages || totalPages === 0}
        on:click={() => changePage(currentPage + 1)}
      >
        Next
      </button>
      <button
        class="pagination-button"
        disabled={currentPage === totalPages || totalPages === 0}
        on:click={() => changePage(totalPages)}
      >
        Last
      </button>
    </div>
  </div>
</div>
{/if}

<style>
  .modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background: rgba(0, 0, 0, 0.5);
    backdrop-filter: blur(5px);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
  }

  .modal-container {
    background: var(--bg-primary);
    width: 90%;
    max-width: 600px;
    max-height: 90vh;
    border-radius: 16px;
    overflow: hidden;
    display: flex;
    flex-direction: column;
    box-shadow: 0 8px 30px rgba(0, 0, 0, 0.12);
  }

  .modal-header {
    padding: 16px;
    display: flex;
    justify-content: space-between;
    align-items: center;
    border-bottom: 1px solid var(--border-color);
  }

  .modal-header h2 {
    margin: 0;
    font-size: 20px;
    font-weight: 700;
  }

  .modal-close-button {
    background: none;
    border: none;
    font-size: 24px;
    cursor: pointer;
    color: var(--text-secondary);
  }

  .tabs-header {
    display: flex;
    border-bottom: 1px solid var(--border-color);
  }

  .tab {
    flex: 1;
    text-align: center;
    padding: 16px 0;
    cursor: pointer;
    font-weight: 600;
    position: relative;
  }

  .tab.active {
    color: var(--accent-color);
  }

  .tab.active::after {
    content: '';
    position: absolute;
    bottom: 0;
    left: 50%;
    width: 60px;
    height: 4px;
    background-color: var(--accent-color);
    transform: translateX(-50%);
    border-radius: 2px;
  }

  .search-and-filter {
    padding: 16px;
    display: flex;
    gap: 12px;
    align-items: center;
    border-bottom: 1px solid var(--border-color);
  }

  .search-container {
    flex: 1;
    position: relative;
  }

  .search-icon {
    position: absolute;
    left: 12px;
    top: 50%;
    transform: translateY(-50%);
    width: 16px;
    height: 16px;
    color: var(--text-secondary);
  }

  .search-container input {
    width: 100%;
    padding: 10px 10px 10px 40px;
    border-radius: 20px;
    border: 1px solid var(--border-color);
    background-color: var(--bg-secondary);
    color: var(--text-primary);
  }

  .pagination-options {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .pagination-options select {
    padding: 8px;
    border-radius: 8px;
    border: 1px solid var(--border-color);
    background-color: var(--bg-secondary);
    color: var(--text-primary);
  }

  .modal-body {
    flex: 1;
    overflow-y: auto;
    padding: 0;
  }

  .loading, .no-results {
    padding: 40px;
    text-align: center;
    color: var(--text-secondary);
  }

  .members-list {
    display: flex;
    flex-direction: column;
  }

  .member-item {
    display: flex;
    align-items: center;
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .member-item:hover {
    background-color: var(--bg-hover);
  }

  .member-avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    overflow: hidden;
    margin-right: 16px;
  }

  .member-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .avatar-text {
    width: 100%;
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    background-color: var(--accent-color);
    color: white;
    font-weight: bold;
    font-size: 20px;
  }

  .member-info {
    flex: 1;
  }

  .member-name {
    font-weight: 600;
    color: var(--text-primary);
    display: flex;
    align-items: center;
  }

  .verified-badge {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    margin-left: 4px;
    background-color: var(--accent-color);
    color: white;
    border-radius: 50%;
    width: 16px;
    height: 16px;
    font-size: 10px;
  }

  .member-username {
    font-size: 14px;
    color: var(--text-secondary);
  }

  .action-button {
    padding: 6px 12px;
    border-radius: 20px;
    font-size: 14px;
    font-weight: 600;
    cursor: pointer;
    border: none;
  }

  .promote {
    background-color: var(--accent-color);
    color: white;
  }

  .demote {
    background-color: transparent;
    border: 1px solid var(--border-color);
    color: var(--text-primary);
  }

  .pagination-controls {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    padding: 16px;
    border-top: 1px solid var(--border-color);
  }

  .pagination-button {
    padding: 6px 12px;
    border-radius: 20px;
    background-color: var(--bg-secondary);
    border: 1px solid var(--border-color);
    color: var(--text-primary);
    cursor: pointer;
    font-size: 14px;
  }

  .pagination-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .page-info {
    margin: 0 8px;
    color: var(--text-secondary);
    font-size: 14px;
  }
</style>
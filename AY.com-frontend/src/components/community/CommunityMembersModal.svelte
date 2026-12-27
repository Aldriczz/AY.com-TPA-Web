<script lang="ts">
  import { onMount } from "svelte";
  import type { CommunityMember } from "../../lib/interface/interfaces";
  import { community as communityAPI } from "../../lib/api/community";
  import { link } from "svelte-routing";
  import Avatar from "../Avatar.svelte";
  import Icon from "../Icon.svelte";
  import VerifiedBadge from "../VerifiedBadge.svelte";
  import { dialog } from "../../lib/actions/dialog";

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

  $: shownPeople = activeTab === "members" ? paginatedMembers : paginatedModerators;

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
        members = response.data.members || [];
        totalMembers = response.data.total;
      }

      const responseModerators = await communityAPI.getCommunityMembersByRole(
        communityId,
        "moderator",
        currentPage,
        itemsPerPage,
        searchTerm
      );

      if (responseModerators.success) {
        moderators = responseModerators.data.members || [];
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
<div class="overlay">
  <div class="dialog" aria-label="Community members" use:dialog={onClose}>
    <div class="dialog-head">
      <h2>Members</h2>
      <button type="button" class="icon-btn" aria-label="Close members" on:click={onClose}><Icon name="close" /></button>
    </div>

    <div class="dialog-body">
      <div class="tabs">
        <button type="button" class="tab" class:active={activeTab === "members"} aria-pressed={activeTab === "members"} on:click={() => switchTab("members")}>Members ({totalMembers || 0})</button>
        <button type="button" class="tab" class:active={activeTab === "moderators"} aria-pressed={activeTab === "moderators"} on:click={() => switchTab("moderators")}>Moderators ({totalModerators || 0})</button>
      </div>

      <div class="filter">
        <label class="search">
          <Icon name="search" size={18} />
          <span class="sr-only">Search members</span>
          <input type="text" class="input" placeholder="Search members" bind:value={searchTerm} on:input={handleSearch} />
        </label>
        <label class="per-page">
          Per page
          <select class="input" on:change={e => setItemsPerPage(parseInt(e.currentTarget.value))}>
            {#each [25, 30, 35] as size (size)}
              <option value={size} selected={itemsPerPage === size}>{size}</option>
            {/each}
          </select>
        </label>
      </div>

      {#if loading}
        <p class="end" role="status">Loading members...</p>
      {:else if shownPeople.length === 0}
        <p class="end">{searchTerm ? `Nobody here matches "${searchTerm}".` : activeTab === "members" ? "There are no members yet." : "There are no moderators yet."}</p>
      {:else}
        <ul class="rows">
          {#each shownPeople as member, index (index)}
            <li>
              <a class="person" href="/profile/{member.user_id}" use:link>
                <Avatar src={member.profile_picture_url} name={member.name} />
                <span class="person-text">
                  <span class="person-name">{member.name}{#if member.is_verified}<VerifiedBadge size="small" />{/if}</span>
                  <span class="person-sub">@{member.username}</span>
                </span>
              </a>
              {#if (isModerator || isOwner) && member.user_id !== currentUserId}
                {#if activeTab === "members"}
                  <button type="button" class="btn small" on:click={() => promoteMember(member.user_id)}>Make moderator</button>
                {:else}
                  <button type="button" class="btn small" on:click={() => demoteModerator(member.user_id)}>Make member</button>
                {/if}
              {/if}
            </li>
          {/each}
        </ul>
      {/if}

      {#if totalPages > 1}
        <div class="pager">
          <button type="button" class="btn small" disabled={currentPage === 1} on:click={() => changePage(currentPage - 1)}>Previous</button>
          <span>Page {currentPage} of {totalPages}</span>
          <button type="button" class="btn small" disabled={currentPage === totalPages} on:click={() => changePage(currentPage + 1)}>Next</button>
        </div>
      {/if}
    </div>
  </div>
</div>
{/if}

<style>
  .tabs {
    margin-top: calc(-1 * var(--s3));
  }

  .filter {
    display: flex;
    flex-wrap: wrap;
    gap: var(--s3);
  }

  .search {
    flex: 1 1 200px;
  }

  .per-page {
    display: flex;
    align-items: center;
    gap: var(--s2);
    color: var(--text-secondary);
    font-size: var(--t-sm);
    white-space: nowrap;
  }

  .per-page select {
    width: auto;
  }
</style>

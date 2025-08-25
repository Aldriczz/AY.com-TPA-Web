<script lang="ts">
  import { onMount } from "svelte";
  import type { Community, User, Thread } from "../../lib/interface/interfaces";
  import { community as communityAPI } from "../../lib/api/community";
  import { thread as threadAPI } from "../../lib/api/thread";
  import { navigate } from "svelte-routing";
  import ThreadSkeleton from "../thread/ThreadSkeleton.svelte";
  import CommunityMembersModal from "../community/CommunityMembersModal.svelte";
  import TopCommunityMembers from "../community/TopCommunityMembers.svelte";
  import JoinRequestsManager from "../community/JoinRequestsManager.svelte";
  import NormalThreadContainer from "../thread/NormalThreadContainer.svelte";
  import { formatExactTimestamp } from "../../utils/helper";

  export let user: User;
  export let communityId: string;

  let communityData: Community | null = null;
  let moderators : User[] = [];
  let threads: Thread[] = [];
  let loading = true;
  let activeTab: "top" | "latest" | "media" | "about" | "manage" = "top";
  let showMembersModal = false;
  let memberCount : number;

  $: isModerator = communityData?.is_moderator || communityData?.is_owner || false;
  $: isOwner = communityData?.is_owner || false;

  async function fetchCommunityDetails() {
    try {
      const response = await communityAPI.getCommunityById(communityId);

      if (response.success) {
        communityData = response.data.community;
      }
      const memberResponse = await communityAPI.getCommunityMemberCount(communityId);
      if (memberResponse.success) {
        memberCount = memberResponse.data.count;
      }
    } catch (error) {
      console.error("Error fetching community details:", error);
    }
  }

  async function fetchThreads() {
    try {
      loading = true;

      let orderBy = "likes";
      if (activeTab === "latest") {
        orderBy = "created_at";
      }

      const response = await threadAPI.getThreadsByCommunityId(communityId, orderBy);
      if (response.success) {
        const newThreads = response.data.threads;
        if (activeTab === "media") {
          threads = newThreads.filter((t : Thread) =>
            (t.media && t.media.length > 0)
          );
        } else {
          threads = newThreads;
        }

      }
    } catch (error) {
      console.error("Error fetching community threads:", error);
    } finally {
      loading = false;
    }
  }

  async function fetchModerators() {
    try {
      loading = true;
      const response = await communityAPI.getCommunityMembersByRole(communityId, "moderator");
      if (response.success) {
        moderators = response.data.members;
      } else {
        console.error("Failed to fetch moderators:", response.message);
      }
    } catch (error) {
      console.error("Error fetching moderators:", error);
    } finally {
      loading = false;
    }
  }

  function switchTab(tab: "top" | "latest" | "media" | "about" | "manage") {
    if (activeTab !== tab) {
      activeTab = tab;
      threads = [];
      loading = false;

      if (tab !== "about" && tab !== "manage") {
        fetchThreads();
      }

      if(tab === "about") {
        fetchModerators();
      }
    }
  }

  async function handleJoinCommunity() {
    if (!communityData) return;

    try {
      const response = await communityAPI.createJoinRequest(communityId);
      if (response.success) {
        if (communityData) {
          communityData.is_requested = true;
        }
      }
    } catch (error) {
      console.error("Error joining community:", error);
    }
  }

  function handleLeaveCommunity() {
    if (!communityData) return;

    communityAPI.leaveCommunity(communityId)
      .then(response => {
        if (response.success) {
          if (communityData) {
            communityData.is_joined = false;
            communityData.member_count = (communityData.member_count || 0) - 1;
          }
        }
      })
      .catch(error => {
        console.error("Error leaving community:", error);
      });
      window.location.reload();
  }

  function openMembersModal() {
    showMembersModal = true;
  }

  function closeMembersModal() {
    showMembersModal = false;
  }

  onMount(() => {
    fetchCommunityDetails();
    fetchThreads();
  });
</script>

<main class="community-detail-container">
  {#if loading && !communityData}
    <div class="loading-skeleton header-skeleton"></div>
  {:else if communityData}
    <div class="community-header">
      <div class="banner-container">
        <img src={communityData.banner_url} alt="{communityData.name} banner" class="community-banner" />
      </div>

      <div class="community-info">
        <div class="community-main-info">
          <div class="community-avatar">
            {#if communityData.logo_url}
              <img src={communityData.logo_url} alt={communityData.name} />
            {:else}
              <div class="avatar-placeholder">
                {communityData.name.substring(0, 2).toUpperCase()}
              </div>
            {/if}
          </div>

          <div class="community-text-info">
            <h1 class="community-name">{communityData.name}</h1>
            <p class="community-description">{communityData.description || "No description provided"}</p>

            <div class="community-categories">
              {#if communityData.Category}
                  <span class="category-tag">{communityData.Category.category_name}</span>
              {/if}
            </div>

            <p class="community-stats">
              <span class="member-count" on:click={openMembersModal}>
                {memberCount || 0} members
              </span>
              {#if communityData.created_at}
                · Created {formatExactTimestamp(communityData.created_at)}
              {/if}
            </p>
          </div>
        </div>

        <div class="action-buttons">
          {#if communityData.is_joined}
            <button type="button" class="leave-button" on:click={handleLeaveCommunity}>
              Leave
            </button>
          {:else if communityData.is_requested}
            <button type="button" class="pending-button" disabled>
              Request Pending
            </button>
          {:else}
            <button type="button" class="join-button" on:click={handleJoinCommunity}>
              Request to Join
            </button>
          {/if}
        </div>
      </div>
    </div>
  {/if}

  <div class="community-content">
    <div class="tab-header">
      <div
        class="tab {activeTab === "top" ? "active" : ""}"
        on:click={() => switchTab("top")}
      >
        Top
      </div>
      <div
        class="tab {activeTab === "latest" ? "active" : ""}"
        on:click={() => switchTab("latest")}
      >
        Latest
      </div>
      <div
        class="tab {activeTab === "media" ? "active" : ""}"
        on:click={() => switchTab("media")}
      >
        Media
      </div>
      <div
        class="tab {activeTab === "about" ? "active" : ""}"
        on:click={() => switchTab("about")}
      >
        About
      </div>
      {#if isModerator || communityData?.is_owner}
        <div
          class="tab {activeTab === "manage" ? "active" : ""}"
          on:click={() => switchTab("manage")}
        >
          Manage
        </div>
      {/if}
    </div>

    {#if activeTab === "top"}
      <div class="top-section">
        <TopCommunityMembers {communityId} />

        <h3 class="section-title">Top Threads</h3>
        {#if loading && threads.length === 0}
          <ThreadSkeleton />
          <ThreadSkeleton />
          <ThreadSkeleton />
        {:else}
          <NormalThreadContainer
            {threads}
            {user}
            {loading}
            isUserCanEdit={false}
          />
        {/if}
      </div>
    {:else if activeTab === "latest"}
      {#if loading && threads.length === 0}
        <ThreadSkeleton />
        <ThreadSkeleton />
        <ThreadSkeleton />
      {:else}
        <NormalThreadContainer
          {threads}
          {user}
          {loading}
          isUserCanEdit={false}
        />
      {/if}
    {:else if activeTab === "media"}
      {#if loading && threads.length === 0}
        <div class="loading-media">
          <div class="loading-spinner"></div>
        </div>
      {:else}
        <NormalThreadContainer
          {threads}
          {user}
          {loading}
          isUserCanEdit={false}
          mediaOnly={true}
        />
      {/if}
    {:else if activeTab === "about"}
      <div class="about-section">
        {#if communityData}
          <div class="about-card">
            <h3>About {communityData.name}</h3>
            <p class="about-description">{communityData.description || "No description provided"}</p>

            <div class="about-details">
              <div class="detail-item">
                <span class="detail-label">Created on:</span>
                <span class="detail-value">{formatExactTimestamp(communityData.created_at)}</span>
              </div>
              <div class="detail-item">
                <span class="detail-label">Members:</span>
                <span class="detail-value member-count" on:click={openMembersModal}>
                  {memberCount || 0} members
                </span>
              </div>
            </div>
          </div>

          <div class="community-rules">
            <div class="rules-header">
              <h3>Community Rules</h3>
            </div>

            <div class="rules-list">
              <div class="rule">
                <div class="rule-content">
                  <h4>{communityData.rule_description}</h4>
                </div>
              </div>
            </div>
          </div>

          <div class="moderators-section">
            <h3>Moderators</h3>
            {#if moderators}
              <div class="moderators-list">
                {#each moderators as moderator, index (index)}
                  <div class="moderator-item" on:click={() => navigate(`/profile/${moderator.user_id}`)}>
                    <div class="moderator-avatar">
                      {#if moderator.profile_picture_url}
                        <img src={moderator.profile_picture_url} alt={moderator.name} />
                      {:else}
                        <div class="avatar-text">{moderator.name[0].toUpperCase()}</div>
                      {/if}
                    </div>
                    <div class="moderator-info">
                      <div class="moderator-name">
                        {moderator.name}
                        {#if moderator.is_verified}
                          <span class="verified-badge">✓</span>
                        {/if}
                      </div>
                      <div class="moderator-username">@{moderator.username}</div>
                    </div>
                  </div>
                {/each}
              </div>
            {:else}
              <p class="no-moderators">No moderators to display.</p>
            {/if}
          </div>
        {/if}
      </div>
    {:else if activeTab === "manage" && isModerator}
      <div class="manage-section">
        <JoinRequestsManager {communityId} />
      </div>
    {/if}
  </div>
</main>

{#if communityData && showMembersModal}
  <CommunityMembersModal
    visible={showMembersModal}
    onClose={closeMembersModal}
    {communityId}
    {isOwner}
    {isModerator}
    currentUserId={user.user_id}
  />
{/if}

<style>
  .community-detail-container {
    width: 100%;
    display: flex;
    flex-direction: column;
  }

  .loading-skeleton {
    background: linear-gradient(
      90deg,
      var(--bg-secondary) 25%,
      var(--bg-primary) 50%,
      var(--bg-secondary) 75%
    );
    background-size: 200% 100%;
    animation: loading 1.5s infinite;
  }

  .header-skeleton {
    height: 300px;
    width: 100%;
    border-radius: 0;
  }

  @keyframes loading {
    0% {
      background-position: 200% 0;
    }
    100% {
      background-position: -200% 0;
    }
  }

  .community-header {
    position: relative;
    border-bottom: 1px solid var(--border-color);
  }

  .banner-container {
    width: 100%;
    height: 200px;
    overflow: hidden;
  }

  .community-banner {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .community-info {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    padding: 12px 16px 16px;
  }

  .community-main-info {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .community-avatar {
    width: 72px;
    height: 72px;
    border-radius: 12px;
    border: 4px solid var(--bg-primary);
    overflow: hidden;
    margin-top: -40px;
    background-color: var(--accent-color);
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .community-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .avatar-placeholder {
    width: 100%;
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: bold;
    font-size: 32px;
    color: white;
  }

  .community-text-info {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .community-name {
    font-size: 24px;
    font-weight: 800;
    margin: 0;
  }

  .community-description {
    color: var(--text-primary);
    font-size: 15px;
    margin: 4px 0;
  }

  .community-categories {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin: 8px 0;
  }

  .category-tag {
    background-color: var(--bg-secondary);
    padding: 4px 12px;
    border-radius: 16px;
    font-size: 12px;
    color: var(--text-secondary);
  }

  .community-stats {
    color: var(--text-secondary);
    font-size: 14px;
    margin: 4px 0 0 0;
  }

  .member-count {
    cursor: pointer;
    color: var(--accent-color);
  }

  .member-count:hover {
    text-decoration: underline;
  }

  .action-buttons {
    margin-top: 8px;
  }

  .join-button, .leave-button, .pending-button {
    padding: 8px 16px;
    border-radius: 20px;
    font-weight: bold;
    cursor: pointer;
    border: none;
    font-size: 15px;
  }

  .join-button {
    background-color: var(--accent-color);
    color: white;
  }

  .leave-button {
    background-color: transparent;
    border: 1px solid var(--border-color);
    color: var(--text-primary);
  }

  .pending-button {
    background-color: var(--bg-secondary);
    color: var(--text-secondary);
    cursor: not-allowed;
  }

  .join-button:hover {
    background-color: var(--accent-hover);
  }

  .leave-button:hover {
    background-color: var(--hover-color);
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
    background-color: var(--accent-color);
    border-radius: 2px;
  }

  .top-section {
    padding: 16px;
  }

  .section-title {
    font-size: 20px;
    font-weight: 700;
    margin: 24px 0 16px 0;
    color: var(--text-primary);
  }

  .loading-media {
    display: flex;
    justify-content: center;
    padding: 40px 0;
  }

  .loading-spinner {
    width: 32px;
    height: 32px;
    border: 3px solid var(--bg-secondary);
    border-top-color: var(--accent-color);
    border-radius: 50%;
    animation: spinner 0.8s linear infinite;
  }

  @keyframes spinner {
    to {
      transform: rotate(360deg);
    }
  }

  .about-section {
    padding: 16px;
    display: flex;
    flex-direction: column;
    gap: 24px;
  }

  .about-card {
    background-color: var(--bg-primary);
    border: 1px solid var(--border-color);
    border-radius: 16px;
    padding: 20px;
  }

  .about-card h3 {
    margin: 0 0 16px 0;
    font-size: 18px;
    font-weight: 700;
  }

  .about-description {
    margin: 0 0 20px 0;
    line-height: 1.5;
    color: var(--text-primary);
  }

  .about-details {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .detail-item {
    display: flex;
    align-items: center;
  }

  .detail-label {
    font-weight: 600;
    margin-right: 8px;
    color: var(--text-secondary);
  }

  .detail-value {
    color: var(--text-primary);
  }

  .community-rules {
    background-color: var(--bg-primary);
    border: 1px solid var(--border-color);
    border-radius: 16px;
    padding: 20px;
  }

  .rules-header {
    margin-bottom: 16px;
  }

  .rules-header h3 {
    font-size: 18px;
    font-weight: 700;
    margin: 0;
  }

  .rules-list {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .rule {
    display: flex;
    gap: 16px;
  }

  .rule-number {
    width: 24px;
    height: 24px;
    display: flex;
    align-items: center;
    justify-content: center;
    background-color: var(--accent-color);
    color: white;
    border-radius: 50%;
    font-weight: bold;
    flex-shrink: 0;
  }

  .rule-content {
    flex: 1;
  }

  .rule-content h4 {
    font-size: 16px;
    font-weight: 600;
    margin: 0 0 4px 0;
    color: var(--text-primary);
  }

  .rule-content p {
    font-size: 14px;
    color: var(--text-secondary);
    margin: 0;
    line-height: 1.4;
  }

  .moderators-section {
    background-color: var(--bg-primary);
    border: 1px solid var(--border-color);
    border-radius: 16px;
    padding: 20px;
  }

  .moderators-section h3 {
    font-size: 18px;
    font-weight: 700;
    margin: 0 0 16px 0;
  }

  .moderators-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .moderator-item {
    display: flex;
    align-items: center;
    padding: 12px;
    border-radius: 12px;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .moderator-item:hover {
    background-color: var(--bg-hover);
  }

  .moderator-avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    overflow: hidden;
    margin-right: 16px;
  }

  .moderator-avatar img {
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

  .moderator-info {
    flex: 1;
  }

  .moderator-name {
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

  .moderator-username {
    font-size: 14px;
    color: var(--text-secondary);
  }

  .no-moderators {
    text-align: center;
    padding: 16px 0;
    color: var(--text-secondary);
  }

  .manage-section {
    padding: 16px;
  }

  @media (max-width: 768px) {
    .community-info {
      flex-direction: column;
      gap: 16px;
    }

    .action-buttons {
      width: 100%;
    }

    .join-button, .leave-button, .pending-button {
      width: 100%;
    }

    .tab {
      font-size: 14px;
      padding: 12px 0;
    }

    .tab.active::after {
      width: 50px;
    }
  }
</style>
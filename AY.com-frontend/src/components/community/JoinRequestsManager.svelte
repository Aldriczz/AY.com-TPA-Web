<script lang="ts">
  import { onMount } from "svelte";
  import type { JoinRequest, User } from "../../lib/interface/interfaces";
  import { community as communityAPI } from "../../lib/api/community";
    import { formatExactTimestamp } from "../../utils/helper";
    import { navigate } from "svelte-routing";

  export let communityId: string;

  let joinRequests: JoinRequest[] = [];
  let loading = true;
  let searchTerm = "";
  let filteredRequests: JoinRequest[] = [];

  $: if (joinRequests) {filteredRequests = joinRequests.filter(request =>
    request.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
    request.username.toLowerCase().includes(searchTerm.toLowerCase())
  );}

  async function fetchJoinRequests() {
    try {
      loading = true;
      const response = await communityAPI.getCommunityJoinRequests(communityId);
      console.log("Join Requests Response:", response);
      if (response.success) {
        joinRequests = response.data.requests;
      }
    } catch (error) {
      console.error("Failed to fetch join requests:", error);
    } finally {
      loading = false;
    }
  }

  async function approveRequest(requestId: string) {
    try {
      const response = await communityAPI.approveJoinRequestToCommunity(requestId);
      if (response.success) {
        joinRequests = joinRequests.filter(request => request.request_id !== requestId);
      }
    } catch (error) {
      console.error("Failed to approve join request:", error);
    }
  }

  async function rejectRequest(requestId: string) {
    try {
      const response = await communityAPI.rejectJoinRequestToCommunity(requestId);
      if (response.success) {
        joinRequests = joinRequests.filter(request => request.request_id !== requestId);
      }
    } catch (error) {
      console.error("Failed to reject join request:", error);
    }
  }

  onMount(() => {
    fetchJoinRequests();
  });
</script>

<div class="join-requests-container">
  <div class="header">
    <h3>Join Requests</h3>
    <div class="search-container">
      <svg viewBox="0 0 24 24" aria-hidden="true" class="search-icon">
        <g><path d="M10.25 3.75c-3.59 0-6.5 2.91-6.5 6.5s2.91 6.5 6.5 6.5c1.795 0 3.419-.726 4.596-1.904 1.178-1.177 1.904-2.801 1.904-4.596 0-3.59-2.91-6.5-6.5-6.5zm-8.5 6.5c0-4.694 3.806-8.5 8.5-8.5s8.5 3.806 8.5 8.5c0 1.986-.682 3.815-1.824 5.262l4.781 4.781-1.414 1.414-4.781-4.781c-1.447 1.142-3.276 1.824-5.262 1.824-4.694 0-8.5-3.806-8.5-8.5z"></path></g>
      </svg>
      <input
        type="text"
        placeholder="Search requests"
        bind:value={searchTerm}
      />
    </div>
  </div>

  <div class="requests-list">
    {#if loading}
      <div class="loading">
        <div class="loading-spinner"></div>
        <span>Loading join requests...</span>
      </div>
    {:else if filteredRequests.length > 0}
      {#each filteredRequests as request, index (index)}
        <div class="request-item">
          <div class="user-info" on:click={() => navigate("/profile/" + request.user_id)}>
            <div class="user-avatar">
              {#if request.profile_picture_url}
                <img src={request.profile_picture_url} alt={request.name} />
              {:else}
                <div class="avatar-text">{request.name[0].toUpperCase()}</div>
              {/if}
            </div>
            <div class="user-details">
              <div class="user-name">
                {request.name}
                {#if request.is_verified}
                  <span class="verified-badge">✓</span>
                {/if}
              </div>
              <div class="user-username">@{request.username}</div>
              <div class="request-date">Requested: {formatExactTimestamp(request.created_at)}</div>
            </div>
          </div>
          <div class="request-actions">
            <button
            type="button"
              class="action-button approve"
              on:click={() => approveRequest(request.request_id)}
            >
              Approve
            </button>
            <button
            type="button"
              class="action-button reject"
              on:click={() => rejectRequest(request.request_id)}
            >
              Reject
            </button>
          </div>
        </div>
      {/each}
    {:else}
      <div class="no-requests">
        {#if searchTerm}
          <p>No requests matching "{searchTerm}"</p>
        {:else}
          <p>No pending join requests.</p>
        {/if}
      </div>
    {/if}
  </div>
</div>

<style>
  .join-requests-container {
    width: 100%;
    background-color: var(--bg-primary);
    border-radius: 16px;
    overflow: hidden;
    display: flex;
    flex-direction: column;
  }

  .header {
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .header h3 {
    font-size: 18px;
    font-weight: 700;
    margin: 0 0 16px 0;
  }

  .search-container {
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

  .requests-list {
    flex: 1;
    overflow-y: auto;
  }

  .loading {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 40px 0;
    color: var(--text-secondary);
  }

  .loading-spinner {
    width: 32px;
    height: 32px;
    border: 3px solid var(--bg-secondary);
    border-top-color: var(--accent-color);
    border-radius: 50%;
    animation: spinner 0.8s linear infinite;
    margin-bottom: 12px;
  }

  @keyframes spinner {
    to {
      transform: rotate(360deg);
    }
  }

  .request-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .user-info {
    display: flex;
    align-items: center;
  }

  .user-avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    overflow: hidden;
    margin-right: 16px;
  }

  .user-avatar img {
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

  .user-details {
    display: flex;
    flex-direction: column;
  }

  .user-name {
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

  .user-username {
    font-size: 14px;
    color: var(--text-secondary);
  }

  .request-date {
    font-size: 12px;
    color: var(--text-secondary);
    margin-top: 4px;
  }

  .request-actions {
    display: flex;
    gap: 8px;
  }

  .action-button {
    padding: 8px 16px;
    border-radius: 20px;
    font-size: 14px;
    font-weight: 600;
    cursor: pointer;
    border: none;
  }

  .approve {
    background-color: var(--accent-color);
    color: white;
  }

  .reject {
    background-color: transparent;
    border: 1px solid var(--border-color);
    color: var(--text-primary);
  }

  .no-requests {
    text-align: center;
    color: var(--text-secondary);
    padding: 40px 0;
  }

  @media (max-width: 768px) {
    .request-item {
      flex-direction: column;
      align-items: flex-start;
    }

    .request-actions {
      margin-top: 16px;
      width: 100%;
    }

    .action-button {
      flex: 1;
      text-align: center;
    }
  }
</style>
<script lang="ts">
  import { onMount } from "svelte";
  import type { Community } from "../../lib/interface/interfaces";
  import Alert from "../Alert.svelte";
  import { community } from "../../lib/api/community";
  import { formatExactTimestamp } from "../../utils/helper";

  let requests: Community[] = [];
  let isLoading = true;
  let error = "";
  let success = "";

  onMount(async () => {
    await loadRequests();
  });

  async function loadRequests() {
    try {
      isLoading = true;
      error = "";
      const response = await community.getAllPendingCommunities();

      if(response.success){
        requests = response.data.communities;
      }

    } catch (err) {
      error = "An error occurred while loading community requests" + err;
    } finally {
      isLoading = false;
    }
  }

  async function handleApprove(request: Community) {
    try {
      if (!confirm(`Are you sure you want to approve community: ${request.name}?`)) {
        return;
      }

      error = "";
      success = "";

      const response = await community.approveRequestToCreateCommunity(request.community_id);
      if(response.success){
          requests = requests.filter(r => r.community_id !== request.community_id);
          success = `Community "${request.name}" has been approved.`;
      }
    } catch (err) {
      error = "An error occurred while approving the community request" + err;
    }
  }

  async function handleReject(request: Community) {
    try {
      if (!confirm(`Are you sure you want to reject community: ${request.name}?`)) {
        return;
      }

      error = "";
      success = "";

      const response = await community.rejectJoinRequestToCommunity(request.community_id);
      if(response.success){
          requests = requests.filter(r => r.community_id !== request.community_id);
          success = `Community "${request.name}" has been rejected.`;
      }
    } catch (err) {
      error = "An error occurred while rejecting the community request" + err;
    }
  }
</script>

<div class="admin-community-requests">
  <h2>Community Creation Requests</h2>

  {#if error}
    <Alert type="error" message={error} />
  {/if}

  {#if success}
    <Alert type="success" message={success} />
  {/if}

  {#if isLoading}
    <div class="loading">
      <div class="loading-spinner"></div>
      <p>Loading community requests...</p>
    </div>
  {:else if !requests}
    <div class="empty-state">
      <p>No community creation requests found</p>
    </div>
  {:else}
    <div class="requests-list">
      {#each requests as request (request.community_id)}
        <div class="request-card" class:approved={request.status === "approved"} class:rejected={request.status === "rejected"}>
          <div class="request-header">
            <h3>{request.name}</h3>
            <span class="status-badge {request.status}">
              {request.status.charAt(0).toUpperCase() + request.status.slice(1)}
            </span>
          </div>

          <div class="request-details">
            <p class="description">{request.description}</p>

            <div class="meta-info">
              <div class="meta-item">
                <span class="label">Created by:</span>
                <span class="value">{request.creator_id}</span>
              </div>
              <div class="meta-item">
                <span class="label">Category:</span>
                <span class="value">{request.Category?.category_name || "Uncategorized"}</span>
              </div>
              <div class="meta-item">
                <span class="label">Requested on:</span>
                <span class="value">{formatExactTimestamp(request.created_at)}</span>
              </div>
            </div>
          </div>

          {#if request.status === "pending"}
            <div class="request-actions">
              <button
                type="button"
                class="action-button approve"
                on:click={() => handleApprove(request)}
              >
                Approve
              </button>
              <button
                type="button"
                class="action-button reject"
                on:click={() => handleReject(request)}
              >
                Reject
              </button>
            </div>
          {:else}
            <div class="decision-info">
              <p>This request has been {request.status}.</p>
            </div>
          {/if}
        </div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .admin-community-requests {
    width: 100%;
  }

  h2 {
    margin-bottom: 20px;
    color: var(--text-primary);
  }

  .refresh-container {
    margin-bottom: 20px;
    display: flex;
    justify-content: flex-end;
  }

  .refresh-button {
    background-color: var(--accent-color);
    color: white;
    border: none;
    border-radius: 30px;
    padding: 10px 18px;
    cursor: pointer;
    font-weight: 600;
    transition: all 0.3s ease;
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .refresh-button:hover:not(:disabled) {
    background-color: #0e8dd6;
    transform: translateY(-2px);
    box-shadow: 0 4px 8px rgba(0, 0, 0, 0.15);
  }

  .refresh-button:active:not(:disabled) {
    transform: translateY(0);
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.1);
  }

  .refresh-button:disabled {
    background-color: #cccccc;
    cursor: not-allowed;
    opacity: 0.7;
  }

  .loading {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 40px 0;
  }

  .loading-spinner {
    width: 40px;
    height: 40px;
    border: 4px solid rgba(0, 0, 0, 0.1);
    border-left-color: var(--accent-color);
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin-bottom: 10px;
  }

  @keyframes spin {
    to { transform: rotate(360deg); }
  }

  .empty-state {
    text-align: center;
    padding: 40px;
    color: var(--text-secondary);
    font-style: italic;
    background-color: var(--bg-secondary);
    border-radius: 8px;
  }

  .requests-list {
    display: flex;
    flex-direction: column;
    gap: 20px;
  }

  .request-card {
    background-color: var(--bg-primary);
    border: 1px solid var(--border-color);
    border-radius: 8px;
    padding: 20px;
    transition: transform 0.2s ease, box-shadow 0.2s ease;
  }

  .request-card:hover {
    transform: translateY(-2px);
    box-shadow: 0 4px 8px rgba(0, 0, 0, 0.1);
  }

  .request-card.approved {
    border-left: 4px solid #2e7d32;
  }

  .request-card.rejected {
    border-left: 4px solid #d32f2f;
  }

  .request-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 15px;
  }

  .request-header h3 {
    margin: 0;
    color: var(--text-primary);
    font-size: 18px;
  }

  .status-badge {
    padding: 4px 8px;
    border-radius: 4px;
    font-size: 12px;
    font-weight: 600;
    text-transform: uppercase;
  }

  .status-badge.pending {
    background-color: #fff8e1;
    color: #ffa000;
  }

  .status-badge.approved {
    background-color: #e8f5e9;
    color: #2e7d32;
  }

  .status-badge.rejected {
    background-color: #ffebee;
    color: #d32f2f;
  }

  .description {
    margin-top: 0;
    margin-bottom: 15px;
    color: var(--text-primary);
    font-size: 14px;
    line-height: 1.5;
  }

  .meta-info {
    margin: 15px 0;
  }

  .meta-item {
    margin-bottom: 5px;
    font-size: 14px;
  }

  .label {
    color: var(--text-secondary);
    font-weight: 500;
    margin-right: 5px;
  }

  .value {
    color: var(--text-primary);
  }

  .request-actions {
    display: flex;
    gap: 12px;
    margin-top: 15px;
    justify-content: flex-end;
  }

  .action-button {
    padding: 10px 18px;
    border: none;
    border-radius: 30px;
    font-weight: 600;
    font-size: 14px;
    cursor: pointer;
    transition: all 0.3s ease;
    display: flex;
    align-items: center;
    justify-content: center;
    min-width: 100px;
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  }

  .action-button.approve {
    background-color: var(--accent-color);
    color: white;
  }

  .action-button.approve:hover {
    background-color: #0e8dd6;
    transform: translateY(-2px);
    box-shadow: 0 4px 8px rgba(0, 0, 0, 0.15);
  }

  .action-button.reject {
    background-color: white;
    color: #d32f2f;
    border: 1px solid #d32f2f;
  }

  .action-button.reject:hover {
    background-color: #ffebee;
    transform: translateY(-2px);
    box-shadow: 0 4px 8px rgba(0, 0, 0, 0.15);
  }

  .action-button:active {
    transform: translateY(0);
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.1);
  }

  .decision-info {
    margin-top: 15px;
    padding: 10px;
    font-style: italic;
    color: var(--text-secondary);
    background-color: var(--bg-secondary);
    border-radius: 8px;
    text-align: center;
  }

  @media (max-width: 768px) {
    .request-header {
      flex-direction: column;
      align-items: flex-start;
      gap: 10px;
    }

    .request-actions {
      justify-content: center;
    }

    .action-button {
      flex: 1;
      min-width: 0;
    }

    .meta-item {
      display: flex;
      flex-direction: column;
      gap: 4px;
    }
  }

  @media (max-width: 480px) {
    .request-card {
      padding: 15px;
    }

    .request-actions {
      flex-direction: column;
    }

    .action-button {
      width: 100%;
    }
  }
</style>
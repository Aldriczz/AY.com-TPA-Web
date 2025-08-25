<script lang="ts">
  import { onMount } from "svelte";
  import type { PremiumRequest } from "../../lib/interface/interfaces";
  import Alert from "../Alert.svelte";
  import { userAPI } from "../../lib/api/user";
  let requests: PremiumRequest[] = [];
  let isLoading = true;
  let error = "";
  let success = "";
  let showImageModal = false;
  let currentImageUrl = "";

  onMount(async () => {
    await loadRequests();
  });

  async function loadRequests() {
    try {
      isLoading = true;
      error = "";

      const response = await userAPI.getPremiumRequests();
      if (response.success) {
        success = response.message;
        requests = response.data;
      } else {
        error = response.message;
      }

    } catch (err) {
      error = "An error occurred while loading premium requests" + err;
    } finally {
      isLoading = false;
    }
  }

  async function handleApprove(request: PremiumRequest) {
    try {
      if (!confirm(`Are you sure you want to approve premium request for: ${request.user_details.username}?`)) {
        return;
      }

      error = "";
      success = "";
      const response = await userAPI.acceptPremiumRequest(request.request_id);
      if(response.success) {
        success = response.message;
      } else {
        error = response.message;
      }
    } catch (err) {
      error = "An error occurred while approving the premium request" + err;
    }
  }

  async function handleReject(request: PremiumRequest) {
    try {
      if (!confirm(`Are you sure you want to reject premium request for: ${request.user_details.name}?`)) {
        return;
      }

      error = "";
      success = "";
      const response = await userAPI.rejectPremiumRequest(request.request_id);
      if(response.success) {
        success = response.message;
      } else {
        error = response.message;
      }
    } catch (err) {
      error = "An error occurred while rejecting the premium request"  + err;
    }
  }

  function closeImageModal() {
    showImageModal = false;
    currentImageUrl = "";
  }

</script>

<div class="admin-premium-requests">
  <h2>Premium Account Requests</h2>

  {#if error}
    <Alert type="error" message={error} />
  {/if}

  {#if success}
    <Alert type="success" message={success} />
  {/if}


  {#if isLoading}
    <div class="loading">
      <div class="loading-spinner"></div>
      <p>Loading premium requests...</p>
    </div>
  {:else if !requests}
    <div class="empty-state">
      <p>No premium account requests found</p>
    </div>
  {:else}
    <div class="requests-list">
      {#each requests as request (request.request_id)}
        <div class="request-card" class:approved={request.status === "approved"} class:rejected={request.status === "rejected"}>
          <div class="request-header">
            <div class="user-info">
              <div class="avatar">
                {#if request.user_details.profile_picture_url}
                  <img src={request.user_details.profile_picture_url} alt={request.user_details.username} />
                {:else}
                  <div class="avatar-placeholder">{request.user_details.name}</div>
                {/if}
              </div>
              <div class="user-details">
                <h3>{request.user_details.name}</h3>
                <span class="username">@{request.user_details.username}</span>
              </div>
            </div>
            <span class="status-badge {request.status}">
              {request.status.charAt(0).toUpperCase() + request.status.slice(1)}
            </span>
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
      {/each}
    </div>
  {/if}

  {#if showImageModal}
    <div class="modal-overlay" on:click={closeImageModal} role="button" tabindex="0" on:keydown={()=>{}}>
      <div class="modal-content" on:click|stopPropagation role="button" tabindex="0" on:keydown={()=>{}}>
        <div class="modal-header">
          <h3>Payment Proof</h3>
          <button type="button" class="close-button" on:click={closeImageModal}>✕</button>
        </div>
        <div class="modal-body">
          <img src={currentImageUrl} alt="Payment Proof" />
        </div>
      </div>
    </div>
  {/if}
</div>

<style>
  .admin-premium-requests {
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

  .user-info {
    display: flex;
    align-items: center;
  }

  .avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    overflow: hidden;
    margin-right: 10px;
  }

  .avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .avatar-placeholder {
    width: 100%;
    height: 100%;
    background-color: var(--accent-color);
    color: white;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: bold;
  }

  .user-details h3 {
    margin: 0;
    font-size: 16px;
    color: var(--text-primary);
  }

  .username {
    font-size: 14px;
    color: var(--text-secondary);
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

  .request-details {
    margin: 15px 0;
    display: flex;
    flex-wrap: wrap;
    gap: 20px;
  }

  .payment-info {
    flex: 1;
    min-width: 250px;
  }

  .info-item {
    margin-bottom: 8px;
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

  .proof-container {
    flex: 1;
    min-width: 250px;
  }

  .proof-label {
    margin-top: 0;
    margin-bottom: 8px;
    font-weight: 500;
    color: var(--text-secondary);
  }

  .proof-image {
    width: 100%;
    height: 150px;
    overflow: hidden;
    border-radius: 4px;
    position: relative;
    cursor: pointer;
  }
  .view-overlay {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: rgba(0, 0, 0, 0.5);
    display: flex;
    align-items: center;
    justify-content: center;
    color: white;
    font-weight: 500;
    opacity: 0;
    transition: opacity 0.3s ease;
  }

  .request-actions {
    display: flex;
    gap: 10px;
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
    border-radius: 4px;
  }

  .modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: rgba(0, 0, 0, 0.7);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
  }

  .modal-content {
    background-color: var(--bg-primary);
    border-radius: 8px;
    width: 90%;
    max-width: 800px;
    max-height: 90vh;
    overflow: hidden;
    display: flex;
    flex-direction: column;
  }

  .modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 15px 20px;
    border-bottom: 1px solid var(--border-color);
  }

  .modal-header h3 {
    margin: 0;
    color: var(--text-primary);
  }

  .close-button {
    background: none;
    border: none;
    font-size: 20px;
    cursor: pointer;
    color: var(--text-secondary);
  }

  .modal-body {
    padding: 20px;
    overflow-y: auto;
    text-align: center;
  }

  .modal-body img {
    max-width: 100%;
    max-height: 70vh;
  }
</style>
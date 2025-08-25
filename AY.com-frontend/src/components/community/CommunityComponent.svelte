<script lang="ts">
  import { navigate } from "svelte-routing";
  import type { Community } from "../../lib/interface/community";
  import { community } from "../../lib/api/community";

  export let communityData: Community;
  export let compact: boolean = false;

  let isProcessing = false;
  let errorMessage = "";
  let successMessage = "";

  function navigateToCommunityDetail() {
    navigate(`/communities/${communityData.community_id}`);
  }

  async function handleJoinRequest(e: MouseEvent) {
    e.stopPropagation();

    if (isProcessing || communityData.is_joined || communityData.is_requested) {
      return;
    }

    isProcessing = true;
    errorMessage = "";
    successMessage = "";

    try {
      const response = await community.createJoinRequest(communityData.community_id);

      if (response.success) {
        successMessage = "Request to join sent successfully";
        communityData.is_requested = true;
      } else {
        errorMessage = response.message || "Failed to send join request";
      }
    } catch (error) {
      errorMessage = error instanceof Error ? error.message : "An error occurred";
    } finally {
      isProcessing = false;

      if (successMessage || errorMessage) {
        setTimeout(() => {
          successMessage = "";
          errorMessage = "";
        }, 3000);
      }
    }
  }
</script>

<div
  class="community-component {compact ? "compact" : ""}"
  on:click={navigateToCommunityDetail}
  role="button" tabindex="0" on:keydown={()=>{}}
>
  <div class="community-header">
    <div class="logo-container">
      {#if communityData.logo_url}
        <img src={communityData.logo_url} alt={`${communityData.name} logo`} class="community-logo" />
      {:else}
        <div class="community-logo-placeholder">
          {communityData.name.substring(0, 2).toUpperCase()}
        </div>
      {/if}
    </div>

    <div class="community-info">
      <div class="community-name-row">
        <span class="community-name">{communityData.name}</span>
      </div>

      <div class="community-details">
        <span class="community-category">{communityData.Category ? communityData.Category.category_name : "General"}</span>
        {#if communityData.member_count !== undefined}
          <span class="community-member-count">{communityData.member_count} {communityData.member_count === 1 ? "member" : "members"}</span>
        {/if}
      </div>
    </div>

    {#if !compact}
      <div class="community-action">
        {#if communityData.is_joined}
          <button type="button" class="joined-button" disabled>Joined</button>
        {:else if communityData.is_requested}
          <button type="button" class="pending-button" disabled>Pending</button>
        {:else}
          <button
          type="button"
            class="join-button"
            on:click={handleJoinRequest}
            disabled={isProcessing}
          >
            {#if isProcessing}
              <div class="spinner"></div>
            {:else}
              Request to Join
            {/if}
          </button>
        {/if}
      </div>
    {/if}
  </div>

  {#if !compact}
    <div class="community-description">
      {communityData.description || "No description available."}
    </div>
  {/if}

  {#if successMessage}
    <div class="success-message">{successMessage}</div>
  {/if}

  {#if errorMessage}
    <div class="error-message">{errorMessage}</div>
  {/if}
</div>

<style>
  .community-component {
    display: flex;
    flex-direction: column;
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .community-component:hover {
    background-color: var(--bg-secondary);
  }

  .community-component.compact {
    padding: 12px;
  }

  .community-header {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .logo-container {
    flex-shrink: 0;
  }

  .community-logo, .community-logo-placeholder {
    width: 50px;
    height: 50px;
    border-radius: 12px;
    object-fit: cover;
    background-color: var(--accent-color);
    display: flex;
    align-items: center;
    justify-content: center;
    color: white;
    font-weight: bold;
    font-size: 20px;
    overflow: hidden;
  }

  .community-component.compact .community-logo,
  .community-component.compact .community-logo-placeholder {
    width: 40px;
    height: 40px;
    border-radius: 8px;
    font-size: 16px;
  }

  .community-info {
    flex: 1;
    min-width: 0;
  }

  .community-name-row {
    display: flex;
    align-items: center;
    gap: 4px;
  }

  .community-name {
    font-weight: 700;
    font-size: 16px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .community-component.compact .community-name {
    font-size: 14px;
  }

  .community-details {
    display: flex;
    gap: 8px;
    margin-top: 2px;
    color: var(--text-secondary);
    font-size: 14px;
  }

  .community-component.compact .community-details {
    font-size: 12px;
  }

  .community-category {
    background-color: var(--bg-tertiary);
    padding: 2px 6px;
    border-radius: 12px;
    font-size: 12px;
  }

  .community-component.compact .community-category {
    font-size: 10px;
    padding: 1px 5px;
  }

  .community-member-count {
    white-space: nowrap;
  }

  .community-action {
    margin-left: auto;
  }

  .join-button, .joined-button, .pending-button {
    padding: 8px 16px;
    border-radius: 9999px;
    border: none;
    font-weight: 600;
    font-size: 14px;
    cursor: pointer;
    transition: background-color 0.2s;
    min-width: 120px;
  }

  .join-button {
    background-color: var(--accent-color);
    color: white;
  }

  .join-button:hover:not(:disabled) {
    background-color: var(--accent-hover);
  }

  .joined-button {
    background-color: var(--bg-tertiary);
    color: var(--text-primary);
  }

  .pending-button {
    background-color: var(--bg-secondary);
    color: var(--text-secondary);
    border: 1px solid var(--border-color);
  }

  .join-button:disabled {
    opacity: 0.7;
    cursor: not-allowed;
  }

  .community-description {
    margin-top: 12px;
    font-size: 15px;
    color: var(--text-primary);
    line-height: 1.4;
  }

  .success-message, .error-message {
    margin-top: 8px;
    padding: 8px 12px;
    border-radius: 8px;
    font-size: 14px;
    animation: fadeIn 0.3s;
  }

  .success-message {
    background-color: rgba(0, 128, 0, 0.1);
    color: green;
  }

  .error-message {
    background-color: rgba(255, 0, 0, 0.1);
    color: red;
  }

  .spinner {
    width: 16px;
    height: 16px;
    border: 2px solid rgba(255, 255, 255, 0.3);
    border-radius: 50%;
    border-top-color: white;
    animation: spin 0.8s linear infinite;
    margin: 0 auto;
  }

  @keyframes fadeIn {
    from { opacity: 0; }
    to { opacity: 1; }
  }

  @keyframes spin {
    to { transform: rotate(360deg); }
  }
</style>
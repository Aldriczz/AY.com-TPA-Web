<script lang="ts">
  import { onMount } from "svelte";
  import type { User } from "../../lib/interface/interfaces";
  import { community as communityAPI } from "../../lib/api/community";
  import { navigate } from "svelte-routing";

  export let communityId: string;

  let members: User[] = [];
  let loading = true;

  async function fetchTopMembers() {
    try {
      loading = true;
      const response = await communityAPI.getTopThreeMembers(communityId);
      if (response.success) {
        members = response.data.members.slice(0, 3);
      }
    } catch (error) {
      console.error("Failed to fetch top community members:", error);
    } finally {
      loading = false;
    }
  }

  function navigateToProfile(userId: string) {
    navigate(`/profile/${userId}`);
  }

  onMount(() => {
    fetchTopMembers();
  });
</script>

<div class="top-members-container">
  <h3 class="section-title">Top Community Members</h3>

  {#if loading}
    <div class="loading">
      <div class="loading-spinner"></div>
      <span>Loading top members...</span>
    </div>
  {:else if members.length > 0}
    <div class="members-grid">
      {#each members as member, index (index)}
        <div class="member-card" on:click={() => navigateToProfile(member.user_id)}>
          <div class="rank-badge">{index + 1}</div>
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
            <div class="member-stats">
              <span class="follower-count">{member.follower_count || 0} followers</span>
            </div>
          </div>
        </div>
      {/each}
    </div>
  {:else}
    <div class="no-members">
      <p>No top members to show yet.</p>
    </div>
  {/if}
</div>

<style>
  .top-members-container {
    background-color: var(--bg-primary);
    border-radius: 16px;
    padding: 20px;
    margin-bottom: 24px;
    border: 1px solid var(--border-color);
  }

  .section-title {
    font-size: 18px;
    font-weight: 700;
    margin: 0 0 16px 0;
    color: var(--text-primary);
  }

  .loading {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 24px 0;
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

  .members-grid {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .member-card {
    display: flex;
    align-items: center;
    padding: 12px;
    border-radius: 12px;
    background-color: var(--bg-secondary);
    cursor: pointer;
    position: relative;
    transition: transform 0.2s, box-shadow 0.2s;
  }

  .member-card:hover {
    transform: translateY(-2px);
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
  }

  .rank-badge {
    position: absolute;
    top: -6px;
    left: -6px;
    width: 24px;
    height: 24px;
    border-radius: 50%;
    background-color: var(--accent-color);
    color: white;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: 700;
    font-size: 14px;
    border: 2px solid var(--bg-primary);
  }

  .member-avatar {
    width: 56px;
    height: 56px;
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
    font-size: 24px;
  }

  .member-info {
    flex: 1;
  }

  .member-name {
    font-weight: 600;
    color: var(--text-primary);
    display: flex;
    align-items: center;
    margin-bottom: 4px;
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
    margin-bottom: 4px;
  }

  .member-stats {
    font-size: 13px;
    color: var(--text-secondary);
  }

  .follower-count {
    font-weight: 500;
  }

  .no-members {
    text-align: center;
    color: var(--text-secondary);
    padding: 24px 0;
  }
</style>
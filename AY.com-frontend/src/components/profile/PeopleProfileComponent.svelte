<script lang="ts">
  import { navigate } from "svelte-routing";
  import type { User } from "../../lib/interface/interfaces";

  export let user: User;
  export let profileUser: User;
  export let showBio: boolean = true;
  export let onFollowClick: (userId: string) => void;

  function navigateToProfile() {
    navigate(`/profile/${profileUser.user_id}`);
  }

  function handleFollowClick(event: Event) {
    event.stopPropagation();
    onFollowClick(profileUser.user_id);
  }
</script>

<div class="user-card" on:click={navigateToProfile} role="button" tabindex="0" on:keydown={(e) => e.key === "Enter" && navigateToProfile()}>
  <div class="user-avatar">
    {#if profileUser.profile_picture_url}
      <img src={profileUser.profile_picture_url} alt={profileUser.name} />
    {:else}
      <div class="avatar-placeholder">{profileUser.name.slice(0, 2).toUpperCase()}</div>
    {/if}
  </div>
  <div class="user-info">
    <div class="user-name">
      {profileUser.name}
      {#if profileUser.is_verified}
        <span class="verified-badge">✓</span>
      {/if}
    </div>
    <div class="username">@{profileUser.username}</div>
    {#if showBio && profileUser.bio}
      <div class="user-bio">{profileUser.bio.slice(0, 100)}{profileUser.bio.length > 100 ? "..." : ""}</div>
    {/if}
    {#if profileUser.user_id !== user.user_id}
      <button
        class="follow-button {profileUser.is_follow ? "following" : ""}"
        on:click={handleFollowClick}
      >
        {profileUser.is_follow ? "Following" : "Follow"}
      </button>
    {/if}
  </div>
</div>

<style>
  .user-card {
    background-color: var(--bg-primary);
    border-radius: 12px;
    padding: 16px;
    cursor: pointer;
    border: 1px solid var(--border-color);
    transition: background-color 0.2s, transform 0.1s;
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    height: 100%;
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.05);
  }

  .user-card:hover {
    background-color: var(--bg-hover);
    transform: translateY(-2px);
    box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
  }

  .user-avatar {
    width: 64px;
    height: 64px;
    border-radius: 50%;
    margin-bottom: 12px;
    overflow: hidden;
    border: 1px solid var(--border-color);
  }

  .user-avatar img {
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
    background-color: var(--accent-color);
    color: white;
    font-weight: bold;
    font-size: 20px;
  }

  .user-info {
    display: flex;
    flex-direction: column;
    flex: 1;
  }

  .user-name {
    font-weight: bold;
    font-size: 16px;
    margin-bottom: 2px;
    color: var(--text-primary);
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .verified-badge {
    margin-left: 4px;
    color: var(--accent-color);
    background-color: var(--accent-color);
    color: white;
    border-radius: 50%;
    width: 16px;
    height: 16px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    font-size: 10px;
  }

  .username {
    color: var(--text-secondary);
    font-size: 14px;
    margin-bottom: 8px;
  }

  .user-bio {
    font-size: 14px;
    color: var(--text-primary);
    margin-bottom: 12px;
    line-height: 1.4;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .follow-button {
    background-color: var(--text-primary);
    color: var(--bg-primary);
    border: none;
    border-radius: 9999px;
    padding: 6px 16px;
    font-weight: 700;
    cursor: pointer;
    transition: background-color 0.2s;
    margin-top: auto;
    width: 100%;
  }

  .follow-button.following {
    background-color: transparent;
    color: var(--text-primary);
    border: 1px solid var(--border-color);
  }

  .follow-button:hover {
    opacity: 0.9;
  }
</style>

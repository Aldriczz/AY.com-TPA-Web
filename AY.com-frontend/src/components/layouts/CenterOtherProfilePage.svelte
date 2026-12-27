<script lang="ts">
    import { onMount } from "svelte";
    import type { User } from "../../lib/interface/interfaces";
    import { formatTimestamp } from "../../utils/helper";
    import { userAPI } from "../../lib/api/user";
    import { navigate } from "svelte-routing";
    import VerifiedBadge from "../VerifiedBadge.svelte";
    import ProfilePostsTab from "../profile/ProfilePostsTab.svelte";
    import ProfileRepliesTab from "../profile/ProfileRepliesTab.svelte";
    import ProfileLikesTab from "../profile/ProfileLikesTab.svelte";
    import ProfileMediaTab from "../profile/ProfileMediaTab.svelte";
    import Alert from "../Alert.svelte";
    import Avatar from "../Avatar.svelte";
    import Icon from "../Icon.svelte";
    import StateMessage from "../StateMessage.svelte";
    import { dialog } from "../../lib/actions/dialog";

    export let user: User;
    export let id : string;
    let otherUser: User;
    let failed = false;
    let showPreviewModal = false;
    let showOptionsModal = false;
    let showReportModal = false;
    let reportReason = "";
    let reportSuccess = false;
    let reportError = "";
    let activeTab: "posts" | "replies" | "likes" | "media" = "posts";

    const openPreviewModal = () => {
        showPreviewModal = true;
    };

    const closePreviewModal = () => {
        showPreviewModal = false;
    };

    const openOptionsModal = () => {
        showOptionsModal = true;
    };

    const closeOptionsModal = () => {
        showOptionsModal = false;
    };

    const openReportModal = () => {
        closeOptionsModal();
        showReportModal = true;
    };

    const closeReportModal = () => {
        showReportModal = false;
        reportReason = "";
        reportSuccess = false;
        reportError = "";
    };

    const getOtherUser = async() => {
        try {
            const response = await userAPI.getUserById(id);
            failed = !response.success;
            if (response.success) {
                otherUser = response.data as User;
            }
        } catch (error) {
            failed = true;
            console.error("Failed to fetch user:", error);
        }
    };

    const handleFollow = async () => {
        try {
            const response = await userAPI.followUser(user.user_id, id);
            if (response.success) {
                otherUser.is_follow = !otherUser.is_follow;
                if (otherUser && typeof otherUser.follower_count === "number") {
                    otherUser.follower_count += otherUser.is_follow ? 1 : -1;
                }
            } else {
                console.error("Error following user:", response.message);
            }
        } catch (error) {
            console.error("Failed to follow user:", error);
        }
    };

    const handleBlock = async () => {
        try {
            const response = await userAPI.blockUser(user.user_id, id);
            if (response.success) {
                alert("User has been blocked.");
                navigate("/");
            } else {
                alert("Failed to block user: " + response.message);
            }
        } catch (error) {
            console.error("Failed to block user:", error);
            alert("An error occurred while trying to block this user.");
        }
        closeOptionsModal();
    };

    const handleReport = async () => {
        if (!reportReason.trim()) {
            reportError = "Please provide a reason for the report.";
            return;
        }

        try {
            const response = await userAPI.reportUser(user.user_id, id, reportReason);
            if (response.success) {
                reportSuccess = true;
                reportError = "";
                setTimeout(closeReportModal, 2000);
            } else {
                reportError = "Failed to submit report: " + response.message;
            }
        } catch (error) {
            console.error("Failed to report user:", error);
            reportError = "An error occurred while trying to report this user.";
        }
    };

    const switchTab = (tab: "posts" | "replies" | "likes" | "media") => {
        activeTab = tab;
    };

    onMount(() => {
        if(user.user_id === id) {
            navigate("/profile");
        }
        getOtherUser();
    });

    $: if (otherUser?.is_banned) {
        navigate("/");
        alert("This user account has been banned.");
    }
</script>

<main>
  {#if otherUser}
    <header class="cover sheet">
      <div class="cover-art">{#if otherUser.banner_url}<img src={otherUser.banner_url} alt="" width="1200" height="400" />{/if}</div>
      <button type="button" class="picture" aria-label="Open the profile picture of {otherUser.name}" on:click={openPreviewModal}><Avatar src={otherUser.profile_picture_url} name={otherUser.name} size={76} /></button>
      <div>
        <h1>{otherUser.name} {#if otherUser.is_verified}<VerifiedBadge size="medium" />{/if}</h1>
        <p class="hint">@{otherUser.username}</p>
      </div>
      {#if otherUser.bio}<p>{otherUser.bio}</p>{/if}
      <p class="cover-line">
        <span><strong>{otherUser.following_count || 0}</strong> following</span>
        <span><strong>{otherUser.follower_count || 0}</strong> {otherUser.follower_count === 1 ? "follower" : "followers"}</span>
        <span>Joined {formatTimestamp(otherUser.created_at)}</span>
      </p>
      <button type="button" class="btn" class:primary={otherUser.is_follow !== true} on:click={handleFollow}>{otherUser.is_follow === true ? "Unfollow" : "Follow"}</button>
    </header>

    <div class="tab-line">
      <div class="tabs">
        <button type="button" class="tab" class:active={activeTab === "posts"} aria-pressed={activeTab === "posts"} on:click={() => switchTab("posts")}>Posts</button>
        <button type="button" class="tab" class:active={activeTab === "replies"} aria-pressed={activeTab === "replies"} on:click={() => switchTab("replies")}>Replies</button>
        <button type="button" class="tab" class:active={activeTab === "likes"} aria-pressed={activeTab === "likes"} on:click={() => switchTab("likes")}>Likes</button>
        <button type="button" class="tab" class:active={activeTab === "media"} aria-pressed={activeTab === "media"} on:click={() => switchTab("media")}>Media</button>
      </div>
      <button type="button" class="icon-btn" aria-label="Report or block {otherUser.name}" title="Report or block" on:click={openOptionsModal}><Icon name="dots" /></button>
    </div>

    {#if activeTab === "posts"}
      <ProfilePostsTab user={otherUser} isMineProfile={false} />
    {:else if activeTab === "replies"}
      <ProfileRepliesTab user={otherUser} />
    {:else if activeTab === "likes"}
      <ProfileLikesTab user={otherUser} />
    {:else if activeTab === "media"}
      <ProfileMediaTab user={otherUser} />
    {/if}
  {:else if failed}
    <div class="missing">
      <StateMessage error title="This profile could not be loaded" text="It may have been removed, or the server did not answer." action="Try again" on:action={getOtherUser} />
    </div>
  {:else}
    <p class="sr-only" role="status">Loading the profile...</p>
    <div class="cover sheet" aria-hidden="true">
      <div class="skeleton-box wait-picture"></div>
      <div class="skeleton-box wait-name"></div>
    </div>
  {/if}
</main>

{#if showPreviewModal}
  <div class="overlay">
    <div class="dialog" aria-label="Profile picture" use:dialog={closePreviewModal}>
      <div class="dialog-head">
        <h2>{otherUser?.name}</h2>
        <button type="button" class="icon-btn" aria-label="Close picture" on:click={closePreviewModal}><Icon name="close" /></button>
      </div>
      <img class="large" src={otherUser?.profile_picture_url} alt="Profile of {otherUser?.name}, large" />
    </div>
  </div>
{/if}

{#if showOptionsModal}
  <div class="overlay">
    <div class="dialog" aria-label="Report or block" use:dialog={closeOptionsModal}>
      <div class="dialog-head">
        <h2>Report or block</h2>
        <button type="button" class="icon-btn" aria-label="Close options" on:click={closeOptionsModal}><Icon name="close" /></button>
      </div>
      <div class="dialog-body">
        <button type="button" class="btn" on:click={openReportModal}><Icon name="flag" size={18} /> Report @{otherUser?.username}</button>
        <button type="button" class="btn danger" on:click={handleBlock}><Icon name="block" size={18} /> Block @{otherUser?.username}</button>
      </div>
    </div>
  </div>
{/if}

{#if showReportModal}
  <div class="overlay">
    <div class="dialog" aria-label="Report a person" use:dialog={closeReportModal}>
      <div class="dialog-head">
        <h2>Report @{otherUser?.username}</h2>
        <button type="button" class="icon-btn" aria-label="Close report" on:click={closeReportModal}><Icon name="close" /></button>
      </div>
      <div class="dialog-body">
        {#if reportSuccess}
          <Alert type="success" message="Your report was sent. An admin reads it." />
        {:else}
          <form on:submit|preventDefault={handleReport}>
            {#if reportError}
              <Alert type="error" message={reportError} autoDismiss={false} />
            {/if}
            <div class="field">
              <label for="report-reason">What is wrong with this account?</label>
              <select class="input" id="report-reason" bind:value={reportReason} required>
                <option value="">Choose a reason</option>
                <option value="spam">Spam</option>
                <option value="harassment">Harassment</option>
                <option value="inappropriate_content">Inappropriate content</option>
                <option value="impersonation">Impersonation</option>
                <option value="other">Other</option>
              </select>
            </div>
            <button type="submit" class="btn primary">Send report</button>
          </form>
        {/if}
      </div>
    </div>
  </div>
{/if}

<style>
  .tab-line {
    display: flex;
    align-items: flex-end;
    gap: var(--s2);
    margin: var(--s3) 0 var(--s4);
  }

  .tabs {
    flex: 1;
    min-width: 0;
    margin: 0;
  }

  .picture {
    border-radius: var(--r2);
  }

  .picture:hover {
    opacity: 0.85;
  }

  .picture:active {
    opacity: 0.7;
  }

  strong {
    color: var(--text-primary);
  }

  .missing {
    margin-top: var(--s5);
  }

  .wait-picture {
    width: 76px;
    height: 76px;
  }

  .wait-name {
    width: 180px;
    height: 28px;
  }

  form {
    display: grid;
    justify-items: start;
    gap: var(--s4);
  }

  form .field {
    width: 100%;
  }

  .large {
    width: 100%;
    max-height: 76dvh;
    aspect-ratio: 1;
    object-fit: contain;
  }
</style>

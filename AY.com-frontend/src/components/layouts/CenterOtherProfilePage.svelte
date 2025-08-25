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

    export let user: User;
    export let id : string;
    let otherUser: User;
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
            if (response.success) {
                otherUser = response.data as User;
            }
        } catch (error) {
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

<main class="content-column">
    <div class="profile-header">
        <div class="banner">
            {#if otherUser?.banner_url}
                <img src={otherUser?.banner_url} alt="Banner" />
            {/if}
        </div>
        <div class="profile-info">
            <div class="profile-actions">
                <div class="profile-picture" on:click={openPreviewModal}>
                    <img src={otherUser?.profile_picture_url} alt="Profile Picture" />
                </div>
                <div class="action-buttons">
                    <button type="button" class="options-button" on:click={openOptionsModal}>
                        <span class="dot"></span>
                        <span class="dot"></span>
                        <span class="dot"></span>
                    </button>
                </div>
            </div>
            <div class="user-details">
                <h1>
                    {otherUser?.name}
                    {#if otherUser?.is_verified}
                        <VerifiedBadge size="large" />
                    {/if}
                </h1>
                <p>@{otherUser?.username}</p>
                {#if otherUser?.bio}
                    <p class="user-bio">{otherUser?.bio}</p>
                {/if}
                <p>Joined {formatTimestamp(otherUser?.created_at)}</p>
                <div class="profile-buttons-container">
                    {#if otherUser}
                        {#if otherUser.is_follow === true}
                            <button type="button" class="primary-button" on:click={handleFollow}>Unfollow</button>
                        {:else}
                            <button type="button" class="primary-button" on:click={handleFollow}>Follow</button>
                        {/if}
                    {/if}
                    <div class="secondary-buttons">
                        <button type="button" class="secondary-button report-button" on:click={openReportModal} title="Report user">
                            <svg viewBox="0 0 24 24" width="16" height="16">
                                <path d="M12 22C6.477 22 2 17.523 2 12S6.477 2 12 2s10 4.477 10 10-4.477 10-10 10zm0-18c-4.418 0-8 3.582-8 8s3.582 8 8 8 8-3.582 8-8-3.582-8-8-8zm-1 6h2v5h-2v-5zm0-3h2v2h-2V7z" fill="currentColor" />
                            </svg>
                            Report
                        </button>
                        <button type="button" class="secondary-button block-button" on:click={handleBlock} title="Block user">
                            <svg viewBox="0 0 24 24" width="16" height="16">
                                <path d="M12 2C6.486 2 2 6.486 2 12s4.486 10 10 10 10-4.486 10-10S17.514 2 12 2zm0 2c4.411 0 8 3.589 8 8 0 1.846-.63 3.543-1.686 4.897l-11.21-11.21A7.946 7.946 0 0 1 12 4zm0 16c-4.411 0-8-3.589-8-8 0-1.846.63-3.543 1.686-4.897l11.21 11.21A7.946 7.946 0 0 1 12 20z" fill="currentColor" />
                            </svg>
                            Block
                        </button>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <div class="profile-stats">
        <div>
            <strong>{otherUser?.following_count || 0}</strong>
            <span>Following</span>
        </div>
        <div>
            <strong>{otherUser?.follower_count || 0}</strong>
            <span>Followers</span>
        </div>
    </div>

    <div class="profile-tabs">
        <button
            type="button"
            class="tab-button {activeTab === "posts" ? "active" : ""}"
            on:click={() => switchTab("posts")}
        >
            <span class="tab-text">Posts</span>
            {#if activeTab === "posts"}
                <div class="active-indicator"></div>
            {/if}
        </button>
        <button
            type="button"
            class="tab-button {activeTab === "replies" ? "active" : ""}"
            on:click={() => switchTab("replies")}
        >
            <span class="tab-text">Replies</span>
            {#if activeTab === "replies"}
                <div class="active-indicator"></div>
            {/if}
        </button>
        <button
            type="button"
            class="tab-button {activeTab === "likes" ? "active" : ""}"
            on:click={() => switchTab("likes")}
        >
            <span class="tab-text">Likes</span>
            {#if activeTab === "likes"}
                <div class="active-indicator"></div>
            {/if}
        </button>
        <button
            type="button"
            class="tab-button {activeTab === "media" ? "active" : ""}"
            on:click={() => switchTab("media")}
        >
            <span class="tab-text">Media</span>
            {#if activeTab === "media"}
                <div class="active-indicator"></div>
            {/if}
        </button>
    </div>

    <div class="tab-content">
        {#if activeTab === "posts"}
            {#if otherUser}
                <ProfilePostsTab user={otherUser} isMineProfile={false} />
            {/if}
        {:else if activeTab === "replies"}
            {#if otherUser}
                <ProfileRepliesTab user={otherUser} />
            {/if}
        {:else if activeTab === "likes"}
            {#if otherUser}
                <ProfileLikesTab user={otherUser} />
            {/if}
        {:else if activeTab === "media"}
            {#if otherUser}
                <ProfileMediaTab user={otherUser} />
            {/if}
        {/if}
    </div>

    {#if showPreviewModal}
        <div class="modal-overlay" on:click={closePreviewModal}>
            <div class="modal-content preview-modal" on:click={(event) => event.stopPropagation()}>
                <img src={otherUser?.profile_picture_url} alt="Profile Picture Preview" />
                <button type="button" class="close-button" on:click={closePreviewModal}>Close</button>
            </div>
        </div>
    {/if}

    {#if showOptionsModal}
        <div class="modal-overlay" on:click={closeOptionsModal}>
            <div class="modal-content options-modal" on:click={(event) => event.stopPropagation()}>
                <div class="modal-header">
                    <h3>Profile options</h3>
                    <button type="button" class="close-button" on:click={closeOptionsModal}>✕</button>
                </div>
                <div class="options-list">
                    <button type="button" class="option-button" on:click={openReportModal}>
                        <span class="option-icon">⚠️</span>
                        <span>Report @{otherUser?.username}</span>
                    </button>
                    <button type="button" class="option-button danger" on:click={handleBlock}>
                        <span class="option-icon">🚫</span>
                        <span>Block @{otherUser?.username}</span>
                    </button>
                </div>
            </div>
        </div>
    {/if}

    {#if showReportModal}
        <div class="modal-overlay" on:click={closeReportModal}>
            <div class="modal-content report-modal" on:click={(event) => event.stopPropagation()}>
                <div class="modal-header">
                    <h3>Report @{otherUser?.username}</h3>
                    <button type="button" class="close-button" on:click={closeReportModal}>✕</button>
                </div>                {#if reportSuccess}
                    <Alert type="success" message="Thank you for your report. We'll review it as soon as possible." />
                {:else}
                    <form on:submit|preventDefault={handleReport}>
                        {#if reportError}
                            <Alert type="error" message={reportError} autoDismiss={false} />
                        {/if}
                        <div class="form-group">
                            <label for="report-reason">Why are you reporting this user?</label>
                            <select id="report-reason" bind:value={reportReason} required>
                                <option value="">Select a reason</option>
                                <option value="spam">Spam</option>
                                <option value="harassment">Harassment</option>
                                <option value="inappropriate_content">Inappropriate content</option>
                                <option value="impersonation">Impersonation</option>
                                <option value="other">Other</option>
                            </select>
                        </div>

                        {#if reportReason === "other"}
                            <div class="form-group">
                                <label for="report-details">Please provide details:</label>
                                <textarea
                                    id="report-details"
                                    placeholder="Provide more details about your report..."
                                    rows="4"
                                ></textarea>
                            </div>
                        {/if}

                        <button type="submit" class="save-button">Submit Report</button>
                    </form>
                {/if}
            </div>
        </div>
    {/if}
</main>

<style>
    #report-reason {
        width: 100%;
        padding: 10px;
        font-size: 14px;
        border: 1px solid var(--border-color);
        border-radius: 8px;
        outline: none;
        background-color: var(--bg-primary);
        color: var(--text-primary);
        transition: border-color 0.2s;
    }
    .profile-header {
        position: relative;
        text-align: center;
    }

    .banner {
        width: 100%;
        height: 200px;
        background-color: #eee;
    }

    .banner img {
        width: 100%;
        height: 200px;
        object-fit: cover;
    }

    .profile-info {
        position: relative;
        margin-top: -50px;
    }

    .profile-actions {
        display: flex;
        justify-content: space-between;
        align-items: flex-start;
        padding: 0 15px;
    }

    .action-buttons {
        margin-top: 15px;
    }

    .options-button {
        background: none;
        border: none;
        cursor: pointer;
        padding: 8px;
        border-radius: 50%;
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        gap: 3px;
        transition: background-color 0.2s;
    }    .options-button:hover {
        background-color: var(--bg-hover, rgba(0, 0, 0, 0.05));
    }

    .dot {
        width: 4px;
        height: 4px;
        background-color: var(--text-secondary, #536471);
        border-radius: 50%;
    }

    .profile-picture {
        cursor: pointer;
    }

    .profile-picture img {
        width: 100px;
        height: 100px;
        border-radius: 50%;
        border: 3px solid white;
        object-fit: cover;
    }

    .user-details {
        padding: 15px;
    }

    .user-details h1 {
        font-size: 24px;
        margin: 10px 0;
    }

    .user-bio {
        margin: 10px 0;
        font-size: 14px;
        line-height: 1.5;
    }
    .profile-buttons-container {
        display: flex;
        flex-direction: column;
        align-items: center;
        gap: 10px;
        margin-top: 15px;
    }    .primary-button {
        background-color: var(--accent-color, #1DA1F2);
        color: var(--text-on-accent, white);
        padding: 8px 16px;
        border: none;
        border-radius: 20px;
        cursor: pointer;
        font-weight: bold;
        max-width: 20%;
        transition: background-color 0.2s;
    }

    .primary-button:hover {
        background-color: var(--accent-color-hover, #1a91da);
    }

    .secondary-buttons {
        display: flex;
        gap: 10px;
    }    .secondary-button {
        background-color: var(--bg-secondary, #f5f8fa);
        color: var(--text-secondary, #657786);
        padding: 8px 16px;
        border: none;
        border-radius: 20px;
        cursor: pointer;
        font-weight: bold;
        transition: background-color 0.2s;
        display: flex;
        align-items: center;
        gap: 5px;
    }

    .secondary-button:hover {
        background-color: var(--bg-secondary-hover, #e1e8ed);
    }

    .report-button {
        color: var(--error-color, #e0245e);
    }

    .block-button {
        color: var(--text-secondary, #657786);
    }    .profile-stats {
        display: flex;
        justify-content: space-around;
        margin: 20px 0;
        padding: 10px;
        border-bottom: 1px solid var(--border-color, #eee);
        color: var(--text-primary, #333);
    }

    .profile-stats div {
        text-align: center;
    }    .modal-overlay {
        position: fixed;
        top: 0;
        left: 0;
        width: 100%;
        height: 100%;
        background: var(--overlay-color, rgba(0, 0, 0, 0.5));
        backdrop-filter: blur(5px);
        display: flex;
        align-items: center;
        justify-content: center;
        z-index: 1000;
    }

    .modal-content {
        background: var(--bg-primary, white);
        padding: 30px;
        border-radius: 12px;
        width: 500px;
        max-width: 90vw;
        max-height: 90vh;
        overflow-y: auto;
        box-shadow: 0 8px 20px var(--shadow-color, rgba(0, 0, 0, 0.2));
        animation: fadeIn 0.3s ease-in-out;
    }

    .preview-modal {
        width: auto;
        max-width: 80vw;
        padding: 20px;
        text-align: center;
    }

    .preview-modal img {
        max-width: 100%;
        max-height: 70vh;
        border-radius: 10px;
    }

    .options-modal {
        width: 300px;
        padding: 0;
        overflow: hidden;
    }

    .options-list {
        display: flex;
        flex-direction: column;
    }    .option-button {
        background: none;
        border: none;
        text-align: left;
        padding: 15px;
        font-size: 16px;
        cursor: pointer;
        display: flex;
        align-items: center;
        transition: background-color 0.2s;
        color: var(--text-primary, #000);
    }

    .option-button:hover {
        background-color: var(--bg-hover, rgba(0, 0, 0, 0.05));
    }

    .option-button.danger {
        color: var(--error-color, #e0245e);
    }

    .option-button.danger:hover {
        background-color: var(--error-bg-light, rgba(224, 36, 94, 0.1));
    }

    .option-icon {
        margin-right: 12px;
        font-size: 18px;
    }

    .report-modal {
        width: 400px;
    }
    .close-button {
        background: none;
        border: none;
        font-size: 20px;
        cursor: pointer;
        color: var(--text-muted, #999);
        transition: color 0.2s;
    }

    .close-button:hover {
        color: var(--text-primary, #333);
    }

    .modal-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        margin-bottom: 20px;
        padding: 15px;
        border-bottom: 1px solid var(--border-color, #eee);
    }

    .modal-header h3 {
        font-size: 20px;
        margin: 0;
        color: var(--text-primary, #333);
    }

    .form-group {
        margin-bottom: 15px;
    }    .form-group label {
        display: block;
        font-size: 14px;
        margin-bottom: 5px;
        color: var(--text-secondary, #555);
    }
    .form-group select,
    .form-group textarea {
        width: 100%;
        padding: 10px;
        font-size: 14px;
        border: 1px solid var(--border-color, #ccc);
        border-radius: 8px;
        outline: none;
        transition: border-color 0.2s;
        box-sizing: border-box;
        background-color: var(--input-bg, white);
        color: var(--text-primary, #333);
    }

    .form-group select:focus,
    .form-group textarea:focus {
        border-color: var(--accent-color, #1DA1F2);
    }

    .form-group textarea {
        resize: vertical;
        min-height: 80px;
    }
    .save-button {
        width: 100%;
        padding: 12px;
        font-size: 16px;
        background-color: var(--accent-color, #1DA1F2);
        color: var(--text-on-accent, white);
        border: none;
        border-radius: 8px;
        cursor: pointer;
        transition: background-color 0.2s;
        font-weight: bold;
    }

    .save-button:hover {
        background-color: var(--accent-color-hover, #0d8ae0);
    }

    .save-button:disabled {
        background-color: var(--accent-color-disabled, #9ad4f9);
        cursor: not-allowed;
    } 

    @keyframes fadeIn {
        from {
            opacity: 0;
            transform: scale(0.9);
        }
        to {
            opacity: 1;
            transform: scale(1);
        }
    }

    @media (max-width: 600px) {
        .modal-content {
            width: 95vw;
            padding: 15px;
        }

        .profile-picture img {
            width: 80px;
            height: 80px;
        }

        .user-details h1 {
            font-size: 20px;
        }
    }

    .profile-tabs {
        display: flex;
        border-bottom: 1px solid var(--border-color, #eff3f4);
        background-color: var(--bg-primary, white);
        position: sticky;
        top: 0;
        z-index: 10;
    }

    .tab-button {
        flex: 1;
        background: transparent;
        border: none;
        padding: 16px 0;
        font-size: 15px;
        font-weight: 600;
        color: var(--text-secondary, #536471);
        cursor: pointer;
        transition: all 0.2s;
        position: relative;
        display: flex;
        flex-direction: column;
        align-items: center;
    }

    .tab-text {
        position: relative;
        z-index: 2;
    }

    .tab-button.active {
        color: var(--text-primary, #0f1419);
    }

    .active-indicator {
        position: absolute;
        bottom: 0;
        width: 50%;
        height: 4px;
        background-color: var(--accent-color, #1DA1F2);
        border-radius: 4px 4px 0 0;
        transition: all 0.3s ease;
    }

    .tab-button:hover:not(.active) {
        color: var(--text-primary, #0f1419);
        background-color: rgba(0, 0, 0, 0.03);
    }

    .tab-content {
        width: 100%;
    }
</style>
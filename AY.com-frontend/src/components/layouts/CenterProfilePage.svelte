<script lang="ts">
    import { onMount } from "svelte";
    import { thread } from "../../lib/api/thread";
    import type { Thread, User } from "../../lib/interface/interfaces";
    import ThreadContainer from "../thread/ThreadContainer.svelte";
    import { formatTimestamp } from "../../utils/helper";
    import { userAPI } from "../../lib/api/user";
    import ProfilePostsTab from "../profile/ProfilePostsTab.svelte";
    import ProfileRepliesTab from "../profile/ProfileRepliesTab.svelte";
    import ProfileLikesTab from "../profile/ProfileLikesTab.svelte";
    import ProfileMediaTab from "../profile/ProfileMediaTab.svelte";
    import VerifiedBadge from "../VerifiedBadge.svelte";

    export let user: User;
    let showEditModal = false;
    let showPreviewModal = false;
    let activeTab: "posts" | "replies" | "likes" | "media" = "posts";

    let profilePicture: File | null = null;
    let bannerPicture: File | null = null;
    let password = "";
    let confirmPassword = "";
    let submitting = false;
    let formError = "";
    let formSuccess = "";
    let bio = user.bio || "";

    const switchTab = (tab: "posts" | "replies" | "likes" | "media") => {
        activeTab = tab;
    };

    const openEditModal = () => {
        profilePicture = null;
        bannerPicture = null;
        password = "";
        confirmPassword = "";
        formError = "";
        formSuccess = "";
        bio = user.bio || "";
        showEditModal = true;
    };

    const closeEditModal = () => {
        showEditModal = false;
    };

    const openPreviewModal = () => {
        showPreviewModal = true;
    };

    const closePreviewModal = () => {
        showPreviewModal = false;
    };

    function handleProfilePictureChange(event: Event) {
        const target = event.target as HTMLInputElement;
        if (target.files && target.files[0]) {
            const file = target.files[0];
            if (!file.type.startsWith("image/")) {
                formError = "Only image files are allowed for the profile picture.";
                profilePicture = null;
                return;
            }
            profilePicture = file;
        }
    }

    function handleBannerFileChange(event: Event) {
        const target = event.target as HTMLInputElement;
        if (target.files && target.files[0]) {
            const file = target.files[0];
            if (!file.type.startsWith("image/")) {
                formError = "Only image files are allowed for the banner picture.";
                bannerPicture = null;
                return;
            }
            bannerPicture = file;
        }
    }

    async function handleUpdateProfile(event: Event) {
        event.preventDefault();
        formError = "";
        formSuccess = "";

        if (password && password !== confirmPassword) {
            formError = "Passwords don't match";
            return;
        }

        submitting = true;

        try {
            const formData = new FormData();
            formData.append("name", user.name);
            formData.append("username", user.username);
            formData.append("email", user.email);
            formData.append("gender", user.gender);
            formData.append("bio", bio);

            if (password) {
                formData.append("password", password);
            }

            if (profilePicture) {
                formData.append("profilePicture", profilePicture);
            }

            if (bannerPicture) {
                formData.append("bannerPicture", bannerPicture);
            }

            if (user.date_of_birth) {
                const dateValue = typeof user.date_of_birth === "string"
                    ? user.date_of_birth
                    : new Date(user.date_of_birth).toISOString().split("T")[0];
                formData.append("dateOfBirth", dateValue);
            }

            const response = await userAPI.updateUser(formData, user.user_id);

            if (response.success) {
                formSuccess = "Profile updated successfully!";

                if (profilePicture) {
                    user.profile_picture_url = URL.createObjectURL(profilePicture);
                }

                if (bannerPicture) {
                    user.banner_url = URL.createObjectURL(bannerPicture);
                }

                user.bio = bio;

                setTimeout(() => {
                    closeEditModal();
                    window.location.reload();
                }, 1500);
            } else {
                formError = response.message;
            }
        } catch (error) {
            formError = "An error occurred while updating your profile";
            console.error("Update profile error:", error);
        } finally {
            submitting = false;
        }
    }
</script>

<main class="content-column">
    <div class="profile-header">
        <div class="banner">
            {#if user.banner_url}
                <img src={user.banner_url} alt="Banner" />
            {/if}
        </div>
        <div class="profile-info">
            <div class="profile-picture" on:click={openPreviewModal}>
                <img src={user.profile_picture_url} alt="Profile Picture" />
            </div>
            <div class="user-details">
                <h1>
                    {user.name}
                    {#if user.is_verified}
                        <VerifiedBadge size="large" />
                    {/if}
                </h1>
                <p class="username">@{user.username}</p>
                {#if user.bio}
                    <p class="user-bio">{user.bio}</p>
                {/if}
                <p class="join-date">Joined {formatTimestamp(user.created_at)}</p>
                <button type="button" class="edit-profile-button" on:click={openEditModal}>Edit Profile</button>
            </div>
        </div>
    </div>

    <div class="profile-stats">
        <div>
            <strong>{user.following_count || 0}</strong>
            <span>Following</span>
        </div>
        <div>
            <strong>{user.follower_count || 0}</strong>
            <span>Followers</span>
        </div>
    </div>

    <div class="profile-tabs">
        <button
            type="button"
            class="tab-button {activeTab === "posts" ? "active" : ""}"
            on:click={() => switchTab("posts")}
        >
            Posts
        </button>
        <button
            type="button"
            class="tab-button {activeTab === "replies" ? "active" : ""}"
            on:click={() => switchTab("replies")}
        >
            Replies
        </button>
        <button
            type="button"
            class="tab-button {activeTab === "likes" ? "active" : ""}"
            on:click={() => switchTab("likes")}
        >
            Likes
        </button>
        <button
            type="button"
            class="tab-button {activeTab === "media" ? "active" : ""}"
            on:click={() => switchTab("media")}
        >
            Media
        </button>
    </div>

    <div class="tab-content">
        {#if activeTab === "posts"}
            <ProfilePostsTab {user} isMineProfile={true} />
        {:else if activeTab === "replies"}
            <ProfileRepliesTab {user} />
        {:else if activeTab === "likes"}
            <ProfileLikesTab {user} />
        {:else if activeTab === "media"}
            <ProfileMediaTab {user} />
        {/if}
    </div>

    {#if showEditModal}
      <div class="modal-overlay" role="button" tabindex="0" on:click={closeEditModal} on:keydown={(e) => e.key === "Escape" && closeEditModal()}>
          <div class="modal-content" role="dialog" on:click={(event) => event.stopPropagation()}>
              <div class="modal-header">
                  <h2>Edit Profile</h2>
                  <button type="button" class="close-button" on:click={closeEditModal}>✕</button>
              </div>

              {#if formError}
                <div class="form-error">{formError}</div>
              {/if}

              {#if formSuccess}
                <div class="form-success">{formSuccess}</div>
              {/if}

              <form on:submit={handleUpdateProfile}>
                  <div class="form-group">
                      <label for="name">Name</label>
                      <input id="name" type="text" bind:value={user.name} placeholder="Enter your name" required />
                  </div>
                  <div class="form-group">
                      <label for="username">Username</label>
                      <input id="username" type="text" bind:value={user.username} placeholder="Enter your username" required />
                  </div>
                  <div class="form-group">
                      <label for="email">Email</label>
                      <input id="email" type="email" bind:value={user.email} placeholder="Enter your email" required />
                  </div>
                  <div class="form-group">
                      <label for="bio">Bio</label>
                      <textarea id="bio" bind:value={bio} placeholder="Tell others about yourself" maxlength="160" rows="3"></textarea>
                      <div class="char-counter">{bio.length}/160</div>
                  </div>
                  <div class="form-group">
                      <label for="password">New Password (leave blank to keep current)</label>
                      <input id="password" type="password" bind:value={password} placeholder="Enter a new password" />
                  </div>
                  {#if password}
                  <div class="form-group">
                      <label for="confirm-password">Confirm New Password</label>
                      <input id="confirm-password" type="password" bind:value={confirmPassword} placeholder="Confirm your new password" />
                  </div>
                  {/if}
                  <div class="form-group">
                      <label for="gender">Gender</label>
                      <select id="gender" bind:value={user.gender} required>
                          <option value="male">Male</option>
                          <option value="female">Female</option>
                          <option value="other">Other</option>
                      </select>
                  </div>
                  <div class="form-group">
                      <label for="dob">Date of Birth</label>
                      <input id="dob" type="date" bind:value={user.date_of_birth} />
                  </div>
                  <div class="form-group">
                      <label for="profile-picture">Profile Picture</label>
                      <div class="file-input-container">
                          <input id="profile-picture" type="file" accept="image/*" on:change={handleProfilePictureChange} />
                          {#if profilePicture}
                            <div class="file-preview">
                              <img src={URL.createObjectURL(profilePicture)} alt="Profile preview" />
                            </div>
                          {/if}
                      </div>
                  </div>
                  <div class="form-group">
                      <label for="background-banner">Background Banner</label>
                      <div class="file-input-container">
                          <input id="background-banner" type="file" accept="image/*" on:change={handleBannerFileChange} />
                          {#if bannerPicture}
                            <div class="file-preview banner-preview">
                              <img src={URL.createObjectURL(bannerPicture)} alt="Banner preview" />
                            </div>
                          {/if}
                      </div>
                  </div>
                  <button type="submit" class="save-button" disabled={submitting}>
                    {submitting ? "Saving..." : "Save Changes"}
                  </button>
              </form>
          </div>
      </div>
    {/if}

    {#if showPreviewModal}
        <div class="modal-overlay" on:click={closePreviewModal}>
            <div class="modal-content preview-modal" on:click={(event) => event.stopPropagation()}>
                <img src={user.profile_picture_url} alt="Profile Picture Preview" />
                <button type="button" class="close-button" on:click={closePreviewModal}>Close</button>
            </div>
        </div>
    {/if}
</main>

<style>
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

    .username {
        color: var(--text-secondary);
        margin: 0;
    }

    .user-bio {
        margin: 10px 0;
        font-size: 14px;
        line-height: 1.5;
    }

    .join-date {
        color: var(--text-secondary);
        font-size: 14px;
    }

    .verified-badge {
        color: #1DA1F2;
        font-size: 18px;
    }

    .edit-profile-button {
        background-color: #1DA1F2;
        color: white;
        padding: 8px 16px;
        border: none;
        border-radius: 20px;
        cursor: pointer;
        margin-top: 10px;
        font-weight: bold;
        transition: background-color 0.2s;
    }

    .edit-profile-button:hover {
        background-color: #1a91da;
    }

    .profile-stats {
        display: flex;
        justify-content: space-around;
        margin: 20px 0;
        padding: 10px;
        border-bottom: 1px solid #eee;
    }

    .profile-stats div {
        text-align: center;
    }

    .profile-tabs {
        display: flex;
        border-bottom: 1px solid var(--border-color);
    }

    .tab-button {
        flex: 1;
        background: none;
        border: none;
        padding: 15px 0;
        font-size: 16px;
        font-weight: 600;
        color: var(--text-secondary);
        cursor: pointer;
        transition: all 0.2s;
        position: relative;
    }

    .tab-button.active {
        color: var(--accent-color);
    }

    .tab-button.active::after {
        content: '';
        position: absolute;
        bottom: 0;
        left: 0;
        width: 100%;
        height: 4px;
        background-color: var(--accent-color);
        border-radius: 4px 4px 0 0;
    }

    .tab-button:hover:not(.active) {
        background-color: var(--bg-hover);
    }

    .tab-content {
        padding: 20px 0;
    }

    .modal-overlay {
        position: fixed;
        top: 0;
        left: 0;
        width: 100%;
        height: 100%;
        background: rgba(0, 0, 0, 0.5);
        backdrop-filter: blur(5px);
        display: flex;
        align-items: center;
        justify-content: center;
        z-index: 1000;
    }

    .modal-content {
        background: white;
        padding: 30px;
        border-radius: 12px;
        width: 500px;
        max-width: 90vw;
        max-height: 90vh;
        overflow-y: auto;
        box-shadow: 0 8px 20px rgba(0, 0, 0, 0.2);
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

    .close-button {
        background: none;
        border: none;
        font-size: 20px;
        cursor: pointer;
        color: #999;
        transition: color 0.2s;
    }

    .close-button:hover {
        color: #333;
    }

    .modal-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        margin-bottom: 20px;
    }

    .modal-header h2 {
        font-size: 24px;
        margin: 0;
        color: #333;
    }

    .form-group {
        margin-bottom: 15px;
    }

    .form-group label {
        display: block;
        font-size: 14px;
        margin-bottom: 5px;
        color: #555;
    }

    .form-group input,
    .form-group select,
    .form-group textarea {
        width: 100%;
        padding: 10px;
        font-size: 14px;
        border: 1px solid #ccc;
        border-radius: 8px;
        outline: none;
        transition: border-color 0.2s;
        box-sizing: border-box;
    }

    .form-group input:focus,
    .form-group select:focus,
    .form-group textarea:focus {
        border-color: #1DA1F2;
    }

    .form-group textarea {
        resize: vertical;
        min-height: 80px;
    }

    .char-counter {
        text-align: right;
        font-size: 12px;
        color: #777;
        margin-top: 5px;
    }

    .file-input-container {
        margin-top: 5px;
    }

    .file-preview {
        margin-top: 10px;
        border-radius: 8px;
        overflow: hidden;
        max-width: 150px;
        max-height: 150px;
    }

    .file-preview img {
        width: 100%;
        height: auto;
        object-fit: cover;
    }

    .banner-preview {
        max-width: 100%;
        height: 100px;
    }

    .banner-preview img {
        width: 100%;
        height: 100px;
        object-fit: cover;
    }

    .save-button {
        width: 100%;
        padding: 12px;
        font-size: 16px;
        background-color: #1DA1F2;
        color: white;
        border: none;
        border-radius: 8px;
        cursor: pointer;
        transition: background-color 0.2s;
        font-weight: bold;
    }

    .save-button:hover {
        background-color: #0d8ae0;
    }

    .save-button:disabled {
        background-color: #9ad4f9;
        cursor: not-allowed;
    }

    .form-error {
        background-color: #ffebee;
        color: #d32f2f;
        padding: 10px;
        border-radius: 8px;
        margin-bottom: 15px;
        font-size: 14px;
    }

    .form-success {
        background-color: #e8f5e9;
        color: #2e7d32;
        padding: 10px;
        border-radius: 8px;
        margin-bottom: 15px;
        font-size: 14px;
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

        .profile-tabs {
            overflow-x: auto;
            scroll-behavior: smooth;
        }

        .tab-button {
            min-width: 90px;
            font-size: 14px;
        }
    }
</style>
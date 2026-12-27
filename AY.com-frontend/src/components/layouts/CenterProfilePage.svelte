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
    import Avatar from "../Avatar.svelte";
    import Icon from "../Icon.svelte";
    import { dialog } from "../../lib/actions/dialog";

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

<main>
  <header class="cover sheet">
    <div class="cover-art">{#if user.banner_url}<img src={user.banner_url} alt="" width="1200" height="400" />{/if}</div>
    <button type="button" class="picture" aria-label="Open your profile picture" on:click={openPreviewModal}><Avatar src={user.profile_picture_url} name={user.name} size={76} /></button>
    <div>
      <h1>{user.name} {#if user.is_verified}<VerifiedBadge size="medium" />{/if}</h1>
      <p class="hint">@{user.username}</p>
    </div>
    {#if user.bio}<p>{user.bio}</p>{/if}
    <p class="cover-line">
      <span><strong>{user.following_count || 0}</strong> following</span>
      <span><strong>{user.follower_count || 0}</strong> {user.follower_count === 1 ? "follower" : "followers"}</span>
      <span>Joined {formatTimestamp(user.created_at)}</span>
    </p>
    <button type="button" class="btn small" on:click={openEditModal}>Edit profile</button>
  </header>

  <div class="tabs">
    <button type="button" class="tab" class:active={activeTab === "posts"} aria-pressed={activeTab === "posts"} on:click={() => switchTab("posts")}>Posts</button>
    <button type="button" class="tab" class:active={activeTab === "replies"} aria-pressed={activeTab === "replies"} on:click={() => switchTab("replies")}>Replies</button>
    <button type="button" class="tab" class:active={activeTab === "likes"} aria-pressed={activeTab === "likes"} on:click={() => switchTab("likes")}>Likes</button>
    <button type="button" class="tab" class:active={activeTab === "media"} aria-pressed={activeTab === "media"} on:click={() => switchTab("media")}>Media</button>
  </div>

  {#if activeTab === "posts"}
    <ProfilePostsTab {user} isMineProfile={true} />
  {:else if activeTab === "replies"}
    <ProfileRepliesTab {user} isMineProfile={true} />
  {:else if activeTab === "likes"}
    <ProfileLikesTab {user} />
  {:else if activeTab === "media"}
    <ProfileMediaTab {user} />
  {/if}
</main>

{#if showEditModal}
  <div class="overlay">
    <div class="dialog" aria-label="Edit profile" use:dialog={closeEditModal}>
      <div class="dialog-head">
        <h2>Edit profile</h2>
        <button type="button" class="icon-btn" aria-label="Close edit profile" on:click={closeEditModal}><Icon name="close" /></button>
      </div>
      <form on:submit={handleUpdateProfile}>
        <div class="dialog-body">
          <div class="field">
            <label for="name">Name</label>
            <input class="input" id="name" type="text" autocomplete="name" bind:value={user.name} required />
          </div>
          <div class="field">
            <label for="username">Username</label>
            <input class="input" id="username" type="text" autocomplete="username" bind:value={user.username} required />
          </div>
          <div class="field">
            <label for="bio">About you</label>
            <textarea class="input" id="bio" bind:value={bio} maxlength="160" rows="3" aria-describedby="bio-count"></textarea>
            <p class="hint" id="bio-count">{bio.length} of 160 characters</p>
          </div>
          <div class="field">
            <label for="profile-picture">Profile picture</label>
            <input class="input" id="profile-picture" type="file" accept="image/*" on:change={handleProfilePictureChange} />
            {#if profilePicture}<img class="preview" src={URL.createObjectURL(profilePicture)} alt="The new profile, before saving" />{/if}
          </div>
          <div class="field">
            <label for="background-banner">Banner</label>
            <input class="input" id="background-banner" type="file" accept="image/*" on:change={handleBannerFileChange} />
            {#if bannerPicture}<img class="preview wide" src={URL.createObjectURL(bannerPicture)} alt="The new banner, before saving" />{/if}
          </div>
          <div class="field">
            <label for="email">Email</label>
            <input class="input" id="email" type="email" autocomplete="email" bind:value={user.email} required />
          </div>
          <div class="pair">
            <div class="field">
              <label for="gender">Gender</label>
              <select class="input" id="gender" bind:value={user.gender} required>
                <option value="male">Male</option>
                <option value="female">Female</option>
                <option value="other">Other</option>
              </select>
            </div>
            <div class="field">
              <label for="dob">Date of birth</label>
              <input class="input" id="dob" type="date" bind:value={user.date_of_birth} />
            </div>
          </div>
          <div class="field">
            <label for="password">New password</label>
            <input class="input" id="password" type="password" autocomplete="new-password" bind:value={password} aria-describedby="password-hint" />
            <p class="hint" id="password-hint">Leave it empty to keep the present one.</p>
          </div>
          {#if password}
            <div class="field">
              <label for="confirm-password">New password again</label>
              <input class="input" id="confirm-password" type="password" autocomplete="new-password" bind:value={confirmPassword} />
            </div>
          {/if}
          {#if formError}<p class="field-error" role="alert">{formError}</p>{/if}
          {#if formSuccess}<p class="done" role="status">{formSuccess}</p>{/if}
        </div>
        <div class="dialog-foot">
          <button type="button" class="btn" on:click={closeEditModal}>Cancel</button>
          <button type="submit" class="btn primary" disabled={submitting}>{submitting ? "Saving..." : "Save profile"}</button>
        </div>
      </form>
    </div>
  </div>
{/if}

{#if showPreviewModal}
  <div class="overlay">
    <div class="dialog" aria-label="Profile picture" use:dialog={closePreviewModal}>
      <div class="dialog-head">
        <h2>{user.name}</h2>
        <button type="button" class="icon-btn" aria-label="Close picture" on:click={closePreviewModal}><Icon name="close" /></button>
      </div>
      <img class="large" src={user.profile_picture_url} alt="Profile of {user.name}, large" />
    </div>
  </div>
{/if}

<style>
  .tabs {
    margin: var(--s3) 0 var(--s4);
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

  .pair {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 190px), 1fr));
    gap: var(--s4);
  }

  .preview {
    width: 96px;
    aspect-ratio: 1;
    border-radius: var(--r2);
    object-fit: cover;
  }

  .preview.wide {
    width: 100%;
    aspect-ratio: 3 / 1;
  }

  .done {
    color: var(--success-color);
    font-weight: 600;
  }

  .large {
    width: 100%;
    max-height: 76dvh;
    aspect-ratio: 1;
    object-fit: contain;
  }
</style>

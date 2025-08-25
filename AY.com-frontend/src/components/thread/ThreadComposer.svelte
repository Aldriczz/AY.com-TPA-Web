<script lang="ts">
    import { onMount } from "svelte";
    import { thread } from "../../lib/api/thread";
    import type {User, Community, CategoryThread } from "../../lib/interface/interfaces";
    import { threadCategories } from "../../lib/api/threadCategories";
    import { community } from "../../lib/api/community";

    let content = "";
    let isPosting = false;
    export let user: User;
    export let parentThreadId: string | null = null;

    let selectedMedia: File[] = [];
    let mediaUrls: string[] = [];
    let mediaTypes: string[] = [];
    let currentSlide = 0;
    let isEditing = false;
    let editIndex = -1;
    let dropdownOpen = false;
    let categoryDropdownOpen = false;
    let communityDropdownOpen = false;
    let errMessage = "";

    type replyOptions = {
        value: string;
        label: string;
    };

    const replyOptions = [
        { value: "everyone", label: "Everyone" },
        { value: "following", label: "Accounts You Follow" },
        { value: "verified", label: "Verified Accounts" }
    ];
    let selectedReplyOption = replyOptions[0];

    let categories: CategoryThread[] = [];
    let selectedCategories: CategoryThread[] = [];
    let loadingCategories = false;

    let userCommunities: Community[] = [];
    let selectedCommunity: Community | null = null;
    let loadingCommunities = false;

    const MAX_CHAR_COUNT = 280;
    $: charCount = content.length;
    $: remainingChars = MAX_CHAR_COUNT - charCount;
    $: progressPercentage = (charCount / MAX_CHAR_COUNT) * 100;
    $: progressColor = remainingChars > 50 ? "#1DA1F2" :
                       remainingChars > 20 ? "#FFAD1F" : "#E0245E";

    let fileInput: HTMLInputElement;

    function handleFileSelect(event: Event) {
        const target = event.target as HTMLInputElement;
        if (!target.files || target.files.length === 0) return;

        const newFiles = Array.from(target.files);
        selectedMedia = [...selectedMedia, ...newFiles];

        newFiles.forEach(file => {
            const url = URL.createObjectURL(file);
            mediaUrls = [...mediaUrls, url];
            mediaTypes = [...mediaTypes, file.type];
        });

        target.value = "";
    }

    function removeMedia(index: number) {
        URL.revokeObjectURL(mediaUrls[index]);

        selectedMedia = selectedMedia.filter((_, i) => i !== index);
        mediaUrls = mediaUrls.filter((_, i) => i !== index);
        mediaTypes = mediaTypes.filter((_, i) => i !== index);

        if (currentSlide >= mediaUrls.length) {
            currentSlide = Math.max(0, mediaUrls.length - 1);
        }
    }

    function startEditing(index: number) {
        isEditing = true;
        editIndex = index;
    }

    function closeEdit() {
        isEditing = false;
        editIndex = -1;
    }

    function goToNextSlide() {
        if (mediaUrls.length > 0) {
            currentSlide = (currentSlide + 1) % mediaUrls.length;
        }
    }

    function goToPrevSlide() {
        if (mediaUrls.length > 0) {
            currentSlide = (currentSlide - 1 + mediaUrls.length) % mediaUrls.length;
        }
    }

    function toggleDropdown() {
        dropdownOpen = !dropdownOpen;
        if (dropdownOpen) {
            categoryDropdownOpen = false;
            communityDropdownOpen = false;
        }
    }

    function toggleCategoryDropdown() {
        categoryDropdownOpen = !categoryDropdownOpen;
        if (categoryDropdownOpen) {
            dropdownOpen = false;
            communityDropdownOpen = false;
        }
    }

    function toggleCommunityDropdown() {
        communityDropdownOpen = !communityDropdownOpen;
        if (communityDropdownOpen) {
            dropdownOpen = false;
            categoryDropdownOpen = false;
        }
    }

    function selectReplyOption(option : replyOptions) {
        selectedReplyOption = option;
        dropdownOpen = false;
    }

    function toggleCategory(category: CategoryThread) {
        const index = selectedCategories.findIndex(c => c.category_id === category.category_id);

        if (index === -1) {
            selectedCategories = [...selectedCategories, category];
        } else {
            selectedCategories = selectedCategories.filter(c => c.category_id !== category.category_id);
        }
    }

    function isCategorySelected(categoryId: string): boolean {
        return selectedCategories.some(category => category.category_id === categoryId);
    }

    function clearCategories() {
        selectedCategories = [];
        categoryDropdownOpen = false;
    }

    function selectCommunity(community: Community | null) {
        selectedCommunity = community;
        communityDropdownOpen = false;
    }

    function handleClickOutside(event : MouseEvent) {
        if (dropdownOpen && !(event.target as HTMLElement).closest(".reply-dropdown")) {
            dropdownOpen = false;
        }
        if (categoryDropdownOpen && !(event.target as HTMLElement).closest(".category-dropdown")) {
            categoryDropdownOpen = false;
        }
        if (communityDropdownOpen && !(event.target as HTMLElement).closest(".community-dropdown")) {
            communityDropdownOpen = false;
        }
    }

    async function fetchCategories() {
        try {
            loadingCategories = true;
            const response = await threadCategories.getAllThreadsCategories();
            if (response.success) {
                categories = response.data;
                console.log("Fetched categories:", categories);
            }
        } catch (error) {
            console.error("Error fetching categories:", error);
        } finally {
            loadingCategories = false;
        }
    }

    async function fetchUserCommunities() {
        try {
            loadingCommunities = true;
            const response = await community.getUserJoinedCommunities(1, 100);
            if (response.success) {
                userCommunities = response.data.communities;
            }
        } catch (error) {
            errMessage = "Error fetching user communities:" + error;
        } finally {
            loadingCommunities = false;
        }
    }

    async function postThread() {
        if (!content.trim() && selectedMedia.length === 0) return;
        if (charCount > MAX_CHAR_COUNT) return;

        isPosting = true;

        try {
            const formData = new FormData();
            if (user.is_admin) {
                formData.append("isAdvertisement", "true");
            } else {
                formData.append("isAdvertisement", "false");
            }

            if (parentThreadId) {
                formData.append("parentThreadId", parentThreadId);
            }
            formData.append("content", content);
            formData.append("userId", user.user_id.toString());
            formData.append("replyPermission", selectedReplyOption.value);

            if (selectedCategories.length > 0) {
                selectedCategories.forEach(category => {
                    console.log("Adding category:", category.category_id);
                    formData.append("categoryIds", category.category_id);
                });
            }

            if (selectedCommunity) {
                console.log("Selected community:", selectedCommunity.community_id);
                formData.append("communityId", selectedCommunity.community_id);
            }

            selectedMedia.forEach((file, index) => {
                const type = mediaTypes[index];

                if (type.startsWith("video/")) {
                    formData.append("videos", file);
                    console.log("Added video file:", file.name);
                } else if (type === "image/gif") {
                    formData.append("gifs", file);
                    console.log("Added GIF file:", file.name);
                } else if (type.startsWith("image/")) {
                    formData.append("images", file);
                    console.log("Added image file:", file.name);
                }
            });

            const response = await thread.createThread(formData);

            if (response.success) {
                content = "";
                selectedMedia = [];
                mediaUrls.forEach(url => URL.revokeObjectURL(url));
                mediaUrls = [];
                mediaTypes = [];
                currentSlide = 0;
                selectedReplyOption = replyOptions[0];
                selectedCategories = [];
                selectedCommunity = null;
                window.location.reload();
            }
        } catch (error) {
            errMessage = "Error posting thread: " + error;
        } finally {
            isPosting = false;
        }
    }

    function isVideo(type: string): boolean {
        return type.startsWith("video/");
    }

    onMount(() => {
        document.addEventListener("click", handleClickOutside);
        fetchCategories();
        fetchUserCommunities();

        return () => {
            mediaUrls.forEach(url => URL.revokeObjectURL(url));
            document.removeEventListener("click", handleClickOutside);
        };
    });
</script>

<div class="composer-container">
    <div class="composer-input">
        {#if user?.profile_picture_url}
            <img src={user.profile_picture_url} alt="User Avatar" class="avatar" />
        {:else}
            <div class="avatar-placeholder"></div>
        {/if}

        <div class="input-wrapper">
            <textarea
                class="input-area"
                placeholder="What's happening?"
                bind:value={content}
                rows="3"
                maxlength={MAX_CHAR_COUNT + 20}
            ></textarea>

            {#if mediaUrls.length > 0}
                <div class="image-preview-container">
                    <div class="image-slider">
                        {#each mediaUrls as url, i (i)}
                            <div class="image-slide" class:active={i === currentSlide}>
                                {#if isVideo(mediaTypes[i])}
                                    <!-- svelte-ignore a11y_media_has_caption -->
                                    <video src={url} controls></video>
                                {:else}
                                    <img src={url} alt="Selected media" />
                                {/if}
                                <button type="button" class="edit-button" on:click={() => startEditing(i)}>
                                    Edit
                                </button>
                                <button type="button" class="close-button" on:click={() => removeMedia(i)}>
                                    ×
                                </button>
                            </div>
                        {/each}
                    </div>

                    {#if mediaUrls.length > 1}
                        <div class="slider-controls">
                            <button type="button" class="nav-button prev" on:click={goToPrevSlide}>←</button>
                            <div class="slide-indicator">
                                {#each mediaUrls as i (i)}
                                    <span class="dot" class:active={+i === currentSlide}></span>
                                {/each}
                            </div>
                            <button type="button" class="nav-button next" on:click={goToNextSlide}>→</button>
                        </div>
                    {/if}
                </div>
            {/if}

            <div class="composer-footer">
                <div class="reply-settings">
                    <div class="reply-dropdown">
                        <button
                            type="button"
                            class="reply-dropdown-button"
                            on:click={toggleDropdown}
                        >
                            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                                <path d="M12 12C14.21 12 16 10.21 16 8C16 5.79 14.21 4 12 4C9.79 4 8 5.79 8 8C8 10.21 9.79 12 12 12ZM12 14C9.33 14 4 15.34 4 18V20H20V18C20 15.34 14.67 14 12 14Z" fill="currentColor" />
                            </svg>
                            {selectedReplyOption.label}
                            <svg width="12" height="12" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                                <path d="M7 10L12 15L17 10H7Z" fill="currentColor" />
                            </svg>
                        </button>

                        {#if dropdownOpen}
                            <div class="dropdown-menu">
                                {#each replyOptions as option (option.value)}
                                    <button
                                        type="button"
                                        class="dropdown-item"
                                        class:selected={option.value === selectedReplyOption.value}
                                        on:click={() => selectReplyOption(option)}
                                    >
                                        {option.label}
                                    </button>
                                {/each}
                            </div>
                        {/if}
                    </div>
                    <span class="reply-info">can reply to this thread</span>

                    <div class="category-dropdown">
                        <button
                            type="button"
                            class="category-dropdown-button"
                            on:click={toggleCategoryDropdown}
                        >
                            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                                <path d="M10 3H4a1 1 0 0 0-1 1v6a1 1 0 0 0 1 1h6a1 1 0 0 0 1-1V4a1 1 0 0 0-1-1zm10 0h-6a1 1 0 0 0-1 1v6a1 1 0 0 0 1 1h6a1 1 0 0 0 1-1V4a1 1 0 0 0-1-1zM10 13H4a1 1 0 0 0-1 1v6a1 1 0 0 0 1 1h6a1 1 0 0 0 1-1v-6a1 1 0 0 0-1-1zm10 0h-6a1 1 0 0 0-1 1v6a1 1 0 0 0 1 1h6a1 1 0 0 0 1-1v-6a1 1 0 0 0-1-1z" fill="currentColor" />
                            </svg>
                            {selectedCategories.length ? `${selectedCategories.length} Categories` : "Select Categories"}
                            <svg width="12" height="12" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                                <path d="M7 10L12 15L17 10H7Z" fill="currentColor" />
                            </svg>
                        </button>

                        {#if categoryDropdownOpen}
                            <div class="dropdown-menu">
                                <div class="dropdown-item categories-header">
                                    <span>Select multiple categories</span>
                                    <button
                                        type="button"
                                        class="clear-button"
                                        on:click={clearCategories}
                                        disabled={selectedCategories.length === 0}
                                    >
                                        Clear
                                    </button>
                                </div>

                                {#if loadingCategories}
                                    <div class="dropdown-item loading">Loading categories...</div>
                                {/if}

                                {#each categories as category (category.category_id)}
                                    <button
                                        type="button"
                                        class="dropdown-item category-item"
                                        class:selected={isCategorySelected(category.category_id)}
                                        on:click={() => toggleCategory(category)}
                                    >
                                        <span>{category.name}</span>
                                        {#if isCategorySelected(category.category_id)}
                                            <span class="checkmark">✓</span>
                                        {/if}
                                    </button>
                                {/each}

                                {#if selectedCategories.length > 0}
                                    <div class="selected-categories">
                                        <span>{selectedCategories.length} selected</span>
                                    </div>
                                {/if}
                            </div>
                        {/if}
                    </div>

                    {#if selectedCategories.length > 0}
                        <div class="selected-category-chips">
                            {#each selectedCategories as category, i (i)}
                                <div class="category-chip">
                                    {category.name}
                                    <button
                                        type="button"
                                        class="remove-category"
                                        on:click={() => toggleCategory(category)}
                                    >
                                        ×
                                    </button>
                                </div>
                            {/each}
                        </div>
                    {/if}

                    <div class="community-dropdown">
                        <button
                            type="button"
                            class="community-dropdown-button"
                            on:click={toggleCommunityDropdown}
                        >
                            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                                <path d="M12 12C14.21 12 16 10.21 16 8C16 5.79 14.21 4 12 4C9.79 4 8 5.79 8 8C8 10.21 9.79 12 12 12ZM12 14C9.33 14 4 15.34 4 18V20H20V18C20 15.34 14.67 14 12 14Z" fill="currentColor" />
                            </svg>
                            {selectedCommunity ? selectedCommunity.name : "Post to Everyone"}
                            <svg width="12" height="12" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                                <path d="M7 10L12 15L17 10H7Z" fill="currentColor" />
                            </svg>
                        </button>

                        {#if communityDropdownOpen}
                            <div class="dropdown-menu">
                                <button
                                    type="button"
                                    class="dropdown-item"
                                    class:selected={selectedCommunity === null}
                                    on:click={() => selectCommunity(null)}
                                >
                                    Everyone
                                </button>
                                {#if loadingCommunities}
                                    <div class="dropdown-item loading">Loading communities...</div>
                                {/if}
                                {#each userCommunities as community (community.community_id)}
                                    <button
                                        type="button"
                                        class="dropdown-item"
                                        class:selected={selectedCommunity && community.community_id === selectedCommunity.community_id}
                                        on:click={() => selectCommunity(community)}
                                    >
                                        {community.name}
                                    </button>
                                {/each}
                            </div>
                        {/if}
                    </div>
                </div>

                <div class="composer-actions">
                    <div class="media-buttons">
                        <button type="button" class="media-button" on:click={() => fileInput.click()} tabindex="0" on:keydown={() => fileInput.click()} aria-label="Add media">
                            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                                <path d="M19 3H5C3.9 3 3 3.9 3 5V19C3 20.1 3.9 21 5 21H19C20.1 21 21 20.1 21 19V5C21 3.9 20.1 3 19 3ZM19 19H5V5H19V19ZM14.14 11.86L11.14 15.73L9 13.14L6 17H18L14.14 11.86Z" fill="currentColor" />
                            </svg>
                        </button>
                        <input
                            type="file"
                            accept="image/*,video/*,.gif"
                            multiple
                            bind:this={fileInput}
                            on:change={handleFileSelect}
                            class="hidden"
                        />
                        <button type="button" class="media-button" aria-label="Add GIF">
                            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                                <path d="M11 8H13V16H11V8ZM12 2C6.48 2 2 6.48 2 12C2 17.52 6.48 22 12 22C17.52 22 22 17.52 22 12C22 6.48 17.52 2 12 2ZM12 20C7.59 20 4 16.41 4 12C4 7.59 7.59 4 12 4C16.41 4 20 7.59 20 12C20 16.41 16.41 20 12 20Z" fill="currentColor" />
                            </svg>
                        </button>
                        <button type="button" class="media-button" aria-label="Add GIF">
                            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                                <path d="M12 17.27L18.18 21L16.54 13.97L22 9.24L14.81 8.63L12 2L9.19 8.63L2 9.24L7.46 13.97L5.82 21L12 17.27Z" fill="currentColor" />
                            </svg>
                        </button>
                        <button type="button" class="media-button" aria-label="Add GIF">
                            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                                <path d="M12 6C13.1 6 14 5.1 14 4C14 2.9 13.1 2 12 2C10.9 2 10 2.9 10 4C10 5.1 10.9 6 12 6ZM12 8C10.9 8 10 8.9 10 10C10 11.1 10.9 12 12 12C13.1 12 14 11.1 14 10C14 8.9 13.1 8 12 8ZM12 14C10.9 14 10 14.9 10 16C10 17.1 10.9 18 12 18C13.1 18 14 17.1 14 16C14 14.9 13.1 14 12 14Z" fill="currentColor" />
                            </svg>
                        </button>
                    </div>

                    <div class="word-counter-container">
                        {#if charCount > 0}
                            <div class="word-counter">
                                <svg width="24" height="24" viewBox="0 0 24 24">
                                    <circle cx="12" cy="12" r="10" fill="none" stroke="#E1E8ED" stroke-width="2"></circle>
                                    <circle
                                        cx="12"
                                        cy="12"
                                        r="10"
                                        fill="none"
                                        stroke={progressColor}
                                        stroke-width="2"
                                        stroke-dasharray={`${progressPercentage * 62.83 / 100} 62.83`}
                                        transform="rotate(-90 12 12)"
                                    ></circle>
                                    <text
                                        x="12"
                                        y="12"
                                        text-anchor="middle"
                                        dominant-baseline="middle"
                                        fill={progressColor}
                                        font-size="9"
                                    >
                                        {remainingChars}
                                    </text>
                                </svg>
                            </div>
                        {/if}

                        <button
                            type="button"
                            class="post-button"
                            disabled={isPosting || (!content.trim() && selectedMedia.length === 0) || charCount > MAX_CHAR_COUNT}
                            on:click={postThread}
                        >
                            {isPosting ? "Posting..." : "Post"}
                        </button>
                    </div>
                </div>
            </div>
        </div>
    </div>

    {#if isEditing && editIndex !== -1}
        <div class="edit-modal">
            <div class="edit-modal-content">
                <div class="edit-header">
                    <button type="button" class="close-edit" on:click={closeEdit}>×</button>
                    <h3>Edit</h3>
                </div>
                <div class="edit-image-container">
                    {#if isVideo(mediaTypes[editIndex])}
                        <video src={mediaUrls[editIndex]} controls>
                            <track kind="captions" src="captions.vtt" srclang="en" label="English" default />
                        </video>
                    {:else}
                        <img src={mediaUrls[editIndex]} alt="Edit media" />
                    {/if}
                </div>
                <div class="edit-actions">
                    <button type="button" on:click={closeEdit}>Cancel</button>
                    <button type="button" on:click={closeEdit}>Apply</button>
                </div>
            </div>
        </div>
    {/if}
</div>

<style>
    .composer-container {
        position: relative;
        border-bottom: 1px solid var(--border-color);
    }

    .composer-input {
        display: flex;
        align-items: flex-start;
        padding: 16px;
        width: 100%;
        box-sizing: border-box;
        background-color: var(--bg-color);
    }

    .avatar {
        width: 40px;
        height: 40px;
        border-radius: 50%;
        object-fit: cover;
    }

    .avatar-placeholder {
        width: 40px;
        height: 40px;
        border-radius: 50%;
        background-color: var(--border-color);
    }

    .input-wrapper {
        flex: 1;
        margin-left: 12px;
        display: flex;
        flex-direction: column;
        width: 100%;
    }

    .input-area {
        padding: 12px 0;
        border: none;
        background-color: transparent;
        color: var(--text-color);
        font-size: 15px;
        line-height: 1.5;
        resize: none;
        outline: none;
        width: 100%;
    }

    .input-area::placeholder {
        color: var(--text-secondary);
    }

    .image-preview-container {
        margin-top: 12px;
        margin-bottom: 12px;
        border-radius: 16px;
        overflow: hidden;
        position: relative;
        border: 1px solid var(--border-color);
    }

    .image-slider {
        position: relative;
        height: 300px;
    }

    .image-slide {
        position: absolute;
        width: 100%;
        height: 100%;
        display: none;
    }

    .image-slide.active {
        display: block;
    }

    .image-slide img,
    .image-slide video {
        width: 100%;
        height: 100%;
        object-fit: cover;
    }

    .edit-button {
        position: absolute;
        bottom: 12px;
        left: 12px;
        background-color: rgba(0, 0, 0, 0.6);
        color: white;
        border: none;
        border-radius: 9999px;
        padding: 4px 12px;
        cursor: pointer;
    }

    .close-button {
        position: absolute;
        top: 12px;
        right: 12px;
        background-color: rgba(0, 0, 0, 0.6);
        color: white;
        border: none;
        border-radius: 50%;
        width: 28px;
        height: 28px;
        display: flex;
        align-items: center;
        justify-content: center;
        font-size: 18px;
        cursor: pointer;
    }

    .slider-controls {
        position: absolute;
        bottom: 0;
        left: 0;
        right: 0;
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 12px;
        background-color: rgba(0, 0, 0, 0.3);
    }

    .nav-button {
        background-color: rgba(255, 255, 255, 0.7);
        border: none;
        border-radius: 50%;
        width: 32px;
        height: 32px;
        display: flex;
        align-items: center;
        justify-content: center;
        cursor: pointer;
    }

    .slide-indicator {
        display: flex;
        gap: 6px;
    }

    .dot {
        width: 8px;
        height: 8px;
        border-radius: 50%;
        background-color: rgba(255, 255, 255, 0.5);
    }

    .dot.active {
        background-color: white;
    }

    .composer-footer {
        display: flex;
        flex-direction: column;
        margin-top: 12px;
    }

    .reply-settings {
        display: flex;
        align-items: center;
        padding: 8px 0;
        margin-bottom: 12px;
        border-top: 1px solid var(--border-color);
        border-bottom: 1px solid var(--border-color);
        flex-wrap: wrap;
        gap: 8px;
    }

    .reply-dropdown, .category-dropdown, .community-dropdown {
        position: relative;
        margin-right: 8px;
    }

    .reply-dropdown-button, .category-dropdown-button, .community-dropdown-button {
        display: flex;
        align-items: center;
        gap: 4px;
        padding: 6px 12px;
        background-color: transparent;
        border: 1px solid var(--border-color);
        border-radius: 16px;
        color: var(--accent-color);
        font-size: 13px;
        font-weight: 600;
        cursor: pointer;
    }

    .dropdown-menu {
        position: absolute;
        top: 100%;
        left: 0;
        z-index: 100;
        min-width: 220px;
        max-width: 300px;
        margin-top: 4px;
        background-color: #000;
        color: #fff;
        border-radius: 8px;
        box-shadow: 0 0 10px rgba(0, 0, 0, 0.5);
        border: 1px solid var(--border-color);
        overflow: hidden;
        max-height: 300px;
        overflow-y: auto;
        backdrop-filter: none;
        -webkit-backdrop-filter: none;
        opacity: 1;
    }

    .dropdown-item {
        display: flex;
        justify-content: space-between;
        align-items: center;
        width: 100%;
        padding: 12px 16px;
        text-align: left;
        background-color: #000;
        color: #fff;
        border: none;
        cursor: pointer;
        font-size: 14px;
    }

    .dropdown-item.categories-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        border-bottom: 1px solid var(--border-color);
        padding: 12px 16px;
        font-weight: bold;
    }

    .clear-button {
        background: none;
        border: none;
        color: var(--accent-color);
        font-size: 12px;
        cursor: pointer;
        padding: 2px 6px;
        border-radius: 4px;
    }

    .clear-button:disabled {
        opacity: 0.5;
        cursor: default;
    }

    .dropdown-item.loading {
        color: #aaa;
        cursor: default;
    }

    .dropdown-item:hover:not(.loading):not(.categories-header):not(.selected-categories) {
        background-color: #333;
    }

    .dropdown-item.selected {
        color: var(--accent-color);
    }

    .category-item {
        position: relative;
    }

    .checkmark {
        color: var(--accent-color);
    }

    .selected-categories {
        padding: 8px 16px;
        border-top: 1px solid var(--border-color);
        color: var(--accent-color);
        font-size: 13px;
        text-align: center;
    }

    .selected-category-chips {
        display: flex;
        flex-wrap: wrap;
        gap: 6px;
        margin-top: 4px;
        max-width: 300px;
    }

    .category-chip {
        display: flex;
        align-items: center;
        gap: 4px;
        background-color: rgba(29, 161, 242, 0.1);
        color: var(--accent-color);
        padding: 4px 8px;
        border-radius: 16px;
        font-size: 12px;
    }

    .remove-category {
        background: none;
        border: none;
        color: var(--accent-color);
        font-size: 14px;
        cursor: pointer;
        padding: 0 2px;
    }

    .reply-info {
        font-size: 13px;
        color: var(--text-secondary);
    }

    .composer-actions {
        display: flex;
        justify-content: space-between;
        align-items: center;
    }

    .media-buttons {
        display: flex;
        gap: 12px;
    }

    .media-button {
        background: none;
        border: none;
        color: var(--accent-color);
        cursor: pointer;
        padding: 8px;
        border-radius: 50%;
    }

    .media-button:hover {
        background-color: var(--hover-bg);
    }

    .word-counter-container {
        display: flex;
        align-items: center;
        gap: 12px;
    }

    .word-counter {
        display: flex;
        align-items: center;
        justify-content: center;
    }

    .word-counter svg {
        display: block;
    }

    .post-button {
        padding: 8px 16px;
        font-size: 14px;
        font-weight: 700;
        background-color: var(--accent-color);
        color: white;
        border: none;
        border-radius: 9999px;
        cursor: pointer;
        transition: background-color 0.2s;
    }

    .post-button:disabled {
        opacity: 0.5;
        cursor: not-allowed;
    }

    .edit-modal {
        position: fixed;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        background-color: rgba(0, 0, 0, 0.8);
        display: flex;
        justify-content: center;
        align-items: center;
        z-index: 1000;
    }

    .edit-modal-content {
        background-color: var(--bg-color);
        border-radius: 16px;
        width: 90%;
        max-width: 500px;
        overflow: hidden;
    }

    .edit-header {
        display: flex;
        align-items: center;
        padding: 12px 16px;
        border-bottom: 1px solid var(--border-color);
        position: relative;
    }

    .edit-header h3 {
        margin: 0;
        flex: 1;
        text-align: center;
    }

    .close-edit {
        background: none;
        border: none;
        font-size: 24px;
        cursor: pointer;
        color: var(--text-color);
        position: absolute;
        left: 16px;
    }

    .edit-image-container {
        height: 300px;
        overflow: hidden;
    }

    .edit-image-container img,
    .edit-image-container video {
        width: 100%;
        height: 100%;
        object-fit: contain;
    }

    .edit-actions {
        display: flex;
        justify-content: flex-end;
        padding: 12px 16px;
        gap: 12px;
    }

    .edit-actions button {
        padding: 8px 16px;
        border-radius: 9999px;
        font-weight: 700;
        cursor: pointer;
    }

    .edit-actions button:first-child {
        background: none;
        border: 1px solid var(--border-color);
    }

    .edit-actions button:last-child {
        background-color: var(--accent-color);
        color: white;
        border: none;
    }
    .hidden {
        display: none;
    }
</style>
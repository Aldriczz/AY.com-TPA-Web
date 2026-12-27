<script lang="ts">
    import { onMount } from "svelte";
    import { thread } from "../../lib/api/thread";
    import type {User, Community, CategoryThread } from "../../lib/interface/interfaces";
    import { threadCategories } from "../../lib/api/threadCategories";
    import { community } from "../../lib/api/community";
    import Avatar from "../Avatar.svelte";
    import Icon from "../Icon.svelte";
    import { dialog } from "../../lib/actions/dialog";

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
            console.error("Error fetching user communities:", error);
            errMessage = "Your communities could not be loaded. You can still post to everyone.";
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
                    formData.append("categoryIds", category.category_id);
                });
            }

            if (selectedCommunity) {
                formData.append("communityId", selectedCommunity.community_id);
            }

            selectedMedia.forEach((file, index) => {
                const type = mediaTypes[index];

                if (type.startsWith("video/")) {
                    formData.append("videos", file);
                } else if (type === "image/gif") {
                    formData.append("gifs", file);
                } else if (type.startsWith("image/")) {
                    formData.append("images", file);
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
            errMessage = `The post was not sent. ${error instanceof Error ? error.message : "Try again."}`;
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

<div class="composer-container sheet">
  <div class="composer-main">
    <Avatar src={user?.profile_picture_url} name={user?.name} />
    <textarea
      placeholder={parentThreadId ? "Write a reply" : "What would you like to post?"}
      aria-label={parentThreadId ? "Your reply" : "Your post"}
      bind:value={content}
      rows="2"
      maxlength={MAX_CHAR_COUNT + 20}
    ></textarea>
  </div>

  {#if mediaUrls.length > 0}
    <div class="preview">
      {#each mediaUrls as url, i (i)}
        <div class="slide" class:active={i === currentSlide}>
          {#if isVideo(mediaTypes[i])}
            <!-- svelte-ignore a11y_media_has_caption -->
            <video src={url} controls></video>
          {:else}
            <img src={url} alt="Selected attachment {i + 1}" />
          {/if}
          <div class="slide-actions">
            <button type="button" class="btn small" on:click={() => startEditing(i)}>View large</button>
            <button type="button" class="btn small" on:click={() => removeMedia(i)}>Remove</button>
          </div>
        </div>
      {/each}

      {#if mediaUrls.length > 1}
        <div class="slide-nav">
          <button type="button" class="icon-btn" on:click={goToPrevSlide} aria-label="Previous attachment"><Icon name="left" /></button>
          <span>{currentSlide + 1} of {mediaUrls.length}</span>
          <button type="button" class="icon-btn" on:click={goToNextSlide} aria-label="Next attachment"><Icon name="right" /></button>
        </div>
      {/if}
    </div>
  {/if}

  {#if selectedCategories.length > 0}
    <div class="chips">
      {#each selectedCategories as category, i (i)}
        <button type="button" class="chip" aria-label="Remove category {category.name}" on:click={() => toggleCategory(category)}>
          <span class="tag">{category.name}</span><Icon name="close" size={14} />
        </button>
      {/each}
    </div>
  {/if}

  {#if errMessage}
    <p class="field-error composer-error" role="alert">{errMessage}</p>
  {/if}

  <div class="composer-footer">
    <button type="button" class="tool" on:click={() => fileInput.click()} title="Add pictures or a video">
      <Icon name="image" size={20} /><span class="tool-label">Media</span>
    </button>
    <input type="file" accept="image/*,video/*,.gif" multiple bind:this={fileInput} on:change={handleFileSelect} hidden aria-label="Pictures or videos" />

    <div class="category-dropdown drop">
      <button type="button" class="tool" aria-expanded={categoryDropdownOpen} on:click={toggleCategoryDropdown} title="Categories">
        <Icon name="label" size={20} /><span class="tool-label">{selectedCategories.length ? `Category (${selectedCategories.length})` : "Category"}</span>
      </button>
      {#if categoryDropdownOpen}
        <div class="menu">
          {#if loadingCategories}
            <p class="menu-note">Loading categories...</p>
          {:else if !categories?.length}
            <p class="menu-note">There are no categories yet.</p>
          {/if}
          {#each categories ?? [] as category (category.category_id)}
            {@const chosen = selectedCategories.some(c => c.category_id === category.category_id)}
            <button type="button" aria-pressed={chosen} on:click|stopPropagation={() => toggleCategory(category)}>
              {category.name}{#if chosen}<Icon name="check" size={18} />{/if}
            </button>
          {/each}
          {#if selectedCategories.length > 0}
            <button type="button" class="clear" on:click={clearCategories}>Clear all</button>
          {/if}
        </div>
      {/if}
    </div>

    <div class="community-dropdown drop">
      <button type="button" class="tool" aria-expanded={communityDropdownOpen} on:click={toggleCommunityDropdown} title="Where to post">
        <Icon name="community" size={20} /><span class="tool-label">{selectedCommunity ? selectedCommunity.name : "Everyone"}</span>
      </button>
      {#if communityDropdownOpen}
        <div class="menu">
          <button type="button" aria-pressed={selectedCommunity === null} on:click={() => selectCommunity(null)}>
            Everyone{#if selectedCommunity === null}<Icon name="check" size={18} />{/if}
          </button>
          {#if loadingCommunities}
            <p class="menu-note">Loading communities...</p>
          {/if}
          {#each userCommunities ?? [] as community (community.community_id)}
            <button type="button" aria-pressed={community.community_id === selectedCommunity?.community_id} on:click={() => selectCommunity(community)}>
              {community.name}{#if community.community_id === selectedCommunity?.community_id}<Icon name="check" size={18} />{/if}
            </button>
          {/each}
        </div>
      {/if}
    </div>

    <div class="reply-dropdown drop">
      <button type="button" class="tool" aria-expanded={dropdownOpen} on:click={toggleDropdown} title="Who can reply">
        <Icon name="message" size={20} /><span class="tool-label">{selectedReplyOption.value === "everyone" ? "All can reply" : selectedReplyOption.label}</span>
      </button>
      {#if dropdownOpen}
        <div class="menu">
          <p class="menu-note">Who can reply</p>
          {#each replyOptions as option (option.value)}
            <button type="button" aria-pressed={option.value === selectedReplyOption.value} on:click={() => selectReplyOption(option)}>
              {option.label}{#if option.value === selectedReplyOption.value}<Icon name="check" size={18} />{/if}
            </button>
          {/each}
        </div>
      {/if}
    </div>

    <div class="send">
      {#if charCount > 0}
        <span class="counter" class:close={remainingChars <= 50} class:over={remainingChars <= 20}>
          <span aria-hidden="true">{remainingChars}</span><span class="sr-only">{remainingChars} characters left</span>
        </span>
      {/if}
      <button
        type="button"
        class="btn primary"
        disabled={isPosting || (!content.trim() && selectedMedia.length === 0) || charCount > MAX_CHAR_COUNT}
        on:click={postThread}
      >
        {isPosting ? "Posting..." : "Post"}
      </button>
    </div>
  </div>

  {#if isEditing && editIndex !== -1}
    <div class="overlay">
      <div class="dialog" aria-label="Attachment" use:dialog={closeEdit}>
        <div class="dialog-head">
          <h2>Attachment {editIndex + 1}</h2>
          <button type="button" class="icon-btn" aria-label="Close attachment" on:click={closeEdit}><Icon name="close" /></button>
        </div>
        {#if isVideo(mediaTypes[editIndex])}
          <!-- svelte-ignore a11y_media_has_caption -->
          <video src={mediaUrls[editIndex]} controls></video>
        {:else}
          <img src={mediaUrls[editIndex]} alt="Selected attachment {editIndex + 1}, large" />
        {/if}
      </div>
    </div>
  {/if}
</div>

<style>
  .composer-container {
    margin-bottom: var(--s3);
  }

  .composer-main {
    display: flex;
    gap: var(--s3);
    padding: var(--s4) 20px var(--s2);
  }

  textarea {
    flex: 1;
    min-width: 0;
    padding: 9px 0;
    border: 0;
    background: none;
    font-size: var(--t-md);
    line-height: 1.45;
    resize: none;
    field-sizing: content;
    max-height: 40vh;
  }

  textarea:focus {
    outline: none;
  }

  /* The whole card shows the focus of its text field */
  .composer-container:has(textarea:focus-visible) {
    border-color: var(--accent-color);
    box-shadow: 0 0 0 1px var(--accent-color);
  }

  .composer-footer {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 2px;
    padding: var(--s2) var(--s3) var(--s2) 10px;
    border-top: 1px solid var(--border-color);
  }

  .drop {
    position: relative;
  }

  .tool {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    min-height: var(--tap);
    padding: 0 10px;
    border-radius: var(--r2);
    color: var(--text-secondary);
    font-weight: 600;
    font-size: var(--t-sm);
  }

  .tool-label {
    max-width: 15ch;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .tool:hover,
  .tool[aria-expanded="true"] {
    background: var(--hover-bg);
    color: var(--text-primary);
  }

  .tool:active {
    background: var(--border-color);
  }

  .menu {
    position: absolute;
    top: calc(100% + 4px);
    left: 0;
    z-index: 30;
    width: 232px;
    max-height: 280px;
    padding: 6px;
    border: 1px solid var(--border-color);
    border-radius: var(--r2);
    background: var(--bg-primary);
    box-shadow: var(--shadow-lift);
    overflow-y: auto;
  }

  .menu button {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--s2);
    width: 100%;
    min-height: 42px;
    padding: 0 var(--s3);
    border-radius: var(--r1);
    font-size: 0.9375rem;
  }

  .menu button:hover {
    background: var(--hover-bg);
  }

  .menu button:active {
    background: var(--border-color);
  }

  .menu button[aria-pressed="true"] {
    font-weight: 700;
  }

  .menu .clear {
    margin-top: 6px;
    border-top: 1px solid var(--border-color);
    border-radius: 0;
    color: var(--accent-color);
    font-weight: 600;
  }

  .menu-note {
    padding: 6px var(--s3);
    color: var(--text-secondary);
    font-size: var(--t-xs);
  }

  .send {
    display: flex;
    align-items: center;
    gap: var(--s3);
    margin-left: auto;
  }

  .counter {
    color: var(--text-secondary);
    font-weight: 600;
    font-size: var(--t-sm);
    font-variant-numeric: tabular-nums;
  }

  .counter.close {
    color: var(--warning-color);
  }

  .counter.over {
    color: var(--error-color);
  }

  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: var(--s1) var(--s3);
    padding: 0 20px var(--s2) 76px;
  }

  .chip {
    display: inline-flex;
    align-items: center;
    gap: var(--s2);
    min-height: 36px;
    color: var(--text-secondary);
  }

  .chip:hover {
    color: var(--error-color);
  }

  .chip:active {
    color: var(--text-primary);
  }

  .composer-error {
    padding: 0 20px var(--s2);
  }

  .preview {
    padding: 0 20px var(--s3);
  }

  .slide {
    position: relative;
    display: none;
  }

  .slide.active {
    display: block;
  }

  .slide img,
  .slide video {
    width: 100%;
    max-height: 340px;
    border-radius: var(--r2);
    background: var(--bg-secondary);
    object-fit: contain;
  }

  .slide-actions {
    position: absolute;
    top: var(--s2);
    right: var(--s2);
    display: flex;
    gap: var(--s2);
  }

  .slide-nav {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: var(--s2);
    padding-top: var(--s1);
    color: var(--text-secondary);
    font-size: var(--t-sm);
  }

  .dialog img,
  .dialog video {
    width: 100%;
    max-height: 72dvh;
    background: var(--bg-secondary);
    object-fit: contain;
  }

  @media (max-width: 700px) {
    .composer-main {
      padding: var(--s3) var(--s4) var(--s1);
    }

    .drop {
      position: static;
    }

    .composer-container {
      position: relative;
    }

    .menu {
      right: var(--s2);
      left: var(--s2);
      width: auto;
    }

    .tool {
      min-width: 44px;
      justify-content: center;
    }

    .tool-label {
      position: absolute;
      width: 1px;
      height: 1px;
      overflow: hidden;
      clip-path: inset(50%);
    }

    .chips {
      padding-left: var(--s4);
    }
  }
</style>

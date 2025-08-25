<script lang="ts">
  import { navigate } from "svelte-routing";
  import type { Thread, User } from "../../lib/interface/interfaces";
  import { formatTimestamp } from "../../utils/helper";
  import { thread as threadApi } from "../../lib/api/thread";
  import { onMount, onDestroy, createEventDispatcher } from "svelte";
  import Alert from "../Alert.svelte";
  import VerifiedBadge from "../VerifiedBadge.svelte";

  const dispatch = createEventDispatcher();

  export let thread: Thread;
  export let showActions = true;
  export let compact = false;
  export let showImages = true;
  export let user : User;
  export let isUserCanEdit = false;

  thread.likes_count = thread.likes_count || 0;
  thread.retweets_count = thread.retweets_count || 0;
  thread.views_count = thread.views_count || 0;
  thread.replies_count = thread.replies_count || 0;

  let currentMediaIndex = 0;
  let isLiked = thread.is_liked || false;
  let isRetweeted = thread.is_retweeted || false;
  let isBookmarked = thread.is_bookmark || false;
  const isReposted = thread.is_reposted || false;
  let isMenuOpen = false;
  let errMessage = "";

  function nextMedia(event: MouseEvent) {
    event.stopPropagation();
    if (thread.media && currentMediaIndex < thread.media.length - 1) {
      currentMediaIndex++;
    }
  }

  function prevMedia(event : MouseEvent) {
    event.stopPropagation();
    if (currentMediaIndex > 0) {
      currentMediaIndex--;
    }
  }

  function toggleMenu(event: MouseEvent) {
    event.stopPropagation();
    isMenuOpen = !isMenuOpen;
  }

  function handleClickOutside(event: MouseEvent) {
    if (isMenuOpen) {
      isMenuOpen = false;
    }
    errMessage = event.detail.toString();
  }

  onMount(() => {
    document.addEventListener("click", handleClickOutside);
  });

  onDestroy(() => {
    document.removeEventListener("click", handleClickOutside);
  });

  function togglePin() {
    dispatch("pinToggle", {
      threadId: thread.thread_id,
      currentPinState: thread.is_pinned || false
    });
  }

  async function handleLike(event : MouseEvent) {
    event.stopPropagation();
    isLiked = !isLiked;
    thread.likes_count += isLiked ? 1 : -1;
    try {
      const response = await threadApi.likeThread(thread.thread_id, user.user_id, thread.user.user_id);
      if (!response.success) {
        isLiked = !isLiked;
        thread.likes_count += isLiked ? 1 : -1;
      }
    } catch (error) {
      errMessage = "Fail" + error;
      isLiked = !isLiked;
      thread.likes_count += isLiked ? 1 : -1;
    }
  }

  async function handleRetweet(event : MouseEvent) {
    event.stopPropagation();
    isRetweeted = !isRetweeted;
    thread.retweets_count += isRetweeted ? 1 : -1;

    try {
      const response = await threadApi.retweetThread(thread.thread_id, user.user_id, thread.user.user_id);
      if (!response.success) {
        isRetweeted = !isRetweeted;
        thread.retweets_count += isRetweeted ? 1 : -1;
      }
    } catch (error) {
      errMessage = "Fail" + error;
      isRetweeted = !isRetweeted;
      thread.retweets_count += isRetweeted ? 1 : -1;
    }
  }

  async function handleBookmark(event : MouseEvent) {
    event.stopPropagation();
    isBookmarked = !isBookmarked;

    try {
      const response = await threadApi.bookmarkThread(thread.thread_id, user.user_id);
      if (!response.success) {
        isBookmarked = !isBookmarked;
      }
    } catch (error) {
      errMessage = "Fail" + error;
      isBookmarked = !isBookmarked;
    }
  }

  function handleReply(event : MouseEvent) {
    event.stopPropagation();
    navigate(`/threadReplies/${thread.thread_id}`);
  }

  async function handleThreadDelete(event : MouseEvent) {
    event.stopPropagation();
    const confirmed = confirm("Are you sure you want to delete this thread? This action cannot be undone.");

    if (confirmed) {
      try {
        const response = await threadApi.deleteThread(thread.thread_id, user.user_id);
        if (response.success) {
          errMessage = response.message;
          window.location.reload();
        }
      } catch (error) {
        console.error("Error deleting thread:", error);
      }
    }
  }

  function isVideo(url: string): boolean {
    if (thread.media && thread.media.find(m => m.media_url === url && m.media_type === "video")) {
      return true;
    }
    return url?.toLowerCase().endsWith(".mp4") ||
           url?.toLowerCase().endsWith(".webm") ||
           url?.toLowerCase().endsWith(".ogg") ||
           url?.includes("video");
  }

  function isGIF(url: string): boolean {
    if (thread.media && thread.media.find(m => m.media_url === url && m.media_type === "gif")) {
      return true;
    }
    return url?.toLowerCase().endsWith(".gif");
  }

  function navigateToThread(event: MouseEvent, mediaIndex?: number) {
    event.stopPropagation();
    if (mediaIndex !== undefined) {
      currentMediaIndex = mediaIndex;
    }
    navigate(`/threadReplies/${thread.thread_id}`);
  }

    function navigateToViewProfile(event : MouseEvent, userId: string) {
      event.stopPropagation();
      if (userId === user.user_id) {
        navigate("/profile");
      } else {
        navigate(`/profile/${userId}`);
      }
    }


  $: if (thread) {
    currentMediaIndex = 0;
  }

  $: hasMultipleMedia = thread.media && thread.media.length > 1;
</script>
<div class="thread" id={"thread-" + thread.thread_id} on:click={() => {navigate(`/threadReplies/${thread.thread_id}`);}} role="button" tabindex="0" on:keydown={() => {navigate(`/threadReplies/${thread.thread_id}`);}}>
  <div class="thread-container">
    {#if isReposted}
      <div class="reposted-indicator">
        <span class="reposted-icon">
          <svg viewBox="0 0 24 24" aria-hidden="true" class="icon-retweet">
            <g><path d="M4.5 3.88l4.432 4.14-1.364 1.46L5.5 7.55V16c0 1.1.896 2 2 2H13v2H7.5c-2.209 0-4-1.79-4-4V7.55L1.432 9.48.068 8.02 4.5 3.88zM16.5 6H11V4h5.5c2.209 0 4 1.79 4 4v8.45l2.068-1.93 1.364 1.46-4.432 4.14-4.432-4.14 1.364-1.46 2.068 1.93V8c0-1.1-.896-2-2-2z"></path></g>
          </svg>
        </span>
        <span class="reposted-text">Reposted</span>
      </div>
    {/if}

    {#if thread?.is_advertisement}
      <div class="reposted-indicator">
        <span class="reposted-text">Advertisement</span>
      </div>
    {/if}

    <div class="thread-content-wrapper">
      <div class="thread-avatar">
        {#if thread.user?.profile_picture_url}
          <img src={thread.user.profile_picture_url} alt="User Avatar" class="avatar" />
        {:else if thread.user?.name}
          <div class="avatar">{thread.user.name.slice(0, 2).toUpperCase()}</div>
        {:else}
          <div class="avatar">??</div>
        {/if}
      </div>

      <div class="thread-content">
        <div class="thread-header">
          <div class="thread-user-info" on:click={(event) => {navigateToViewProfile(event, thread.user?.user_id);}} role="button" tabindex="0" on:keydown={() => {}}>
            <span class="thread-username">{thread.user?.name || "Unknown User"}</span>
            {#if thread.user?.is_verified}
              <VerifiedBadge size="small" />
            {/if}
            <span class="thread-handle">@{thread.user?.username || "unknown"}</span>
            <span class="thread-time">· {formatTimestamp(thread.created_at)}</span>
          </div>
          {#if !compact}
            <div class="thread-menu">
              <div class="dots" on:click={toggleMenu} role="button" tabindex="0" on:keydown={()=> {}}>
                <svg viewBox="0 0 24 24" aria-hidden="true" width="18" height="18">
                  <g><path d="M3 12c0-1.1.9-2 2-2s2 .9 2 2-.9 2-2 2-2-.9-2-2zm9 0c0-1.1.9-2 2-2s2 .9 2 2-.9 2-2 2-2-.9-2-2zm9 0c0-1.1.9-2 2-2s2 .9 2 2-.9 2-2 2-2-.9-2-2z"></path></g>
                </svg>
              </div>

              {#if isMenuOpen}
                <div class="menu-dropdown" on:click|stopPropagation={() => {}} role="button" tabindex="0" on:keydown={() => {}}>
                  <div class="menu-item">Not interested in this post</div>
                  <div class="menu-item">Follow @{thread.user?.username}</div>
                  <div class="menu-item">Mute @{thread.user?.username}</div>
                  <div class="menu-item">Block @{thread.user?.username}</div>
                  {#if isUserCanEdit}
                    <div class="menu-item" on:click={handleThreadDelete} role="button" tabindex="0" on:keydown={()=>{}}>Delete</div>
                    <div class="menu-item" on:click={togglePin} role="button" tabindex="0" on:keydown={()=>{}}>Pin</div>
                  {/if}
                </div>
              {/if}
            </div>
          {/if}
        </div>

        <div class="thread-text">{thread.content}</div>

        {#if thread.categories}
            <div class="thread-category">
              {#each thread.categories as category, i (i)}
                <span class="category-tag">{category.name}</span>
              {/each}
            </div>
        {/if}

        {#if showImages && thread.media && thread.media.length > 0}
          {#if thread.media.length > 2}
            <div class="media-grid">
              {#each thread.media.slice(0, 6) as media, i (i)}
                <div
                role="button" tabindex="0" on:keydown={() => {}}
                  class="grid-item"
                  class:grid-item-1={thread.media.length === 1}
                  class:grid-item-2={thread.media.length === 2}
                  class:more-indicator={i === 5 && thread.media.length > 6}
                  on:click={(e) => navigateToThread(e, i)}
                >
                  {#if isVideo(media.media_url)}
                    <video
                      src={media.media_url}
                      class="media-content"
                      controls
                      preload="metadata"
                      on:click|stopPropagation={(e) => {
                        const target = e.target as HTMLVideoElement;
                        if (target.paused) target.play(); else target.pause();
                        e.preventDefault();
                      }}
                    >
                      <track kind="captions">
                    </video>
                    <div class="media-overlay video-indicator" on:click|stopPropagation={(e) => navigateToThread(e, i)}>
                      <svg viewBox="0 0 24 24" fill="white">
                        <path d="M8 5v14l11-7z"></path>
                      </svg>
                    </div>
                  {:else if isGIF(media.media_url)}
                    <!-- svelte-ignore a11y_no_noninteractive_element_to_interactive_role -->
                    <img
                      src={media.media_url}
                      alt="GIF"
                      class="media-content"
                      on:click|stopPropagation={(e) => navigateToThread(e, i)}
                      role="button" tabindex="0" on:keydown={()=>{}}
                    />
                    <div class="media-overlay gif-indicator">GIF</div>
                  {:else}
                    <!-- svelte-ignore a11y_no_noninteractive_element_to_interactive_role -->
                    <img
                      src={media.media_url}
                      alt="Thread media"
                      class="media-content"
                      on:click|stopPropagation={(e) => navigateToThread(e, i)}
                      role="button" tabindex="0" on:keydown={()=>{}}
                    />
                  {/if}

                  {#if i === 5 && thread.media.length > 6}
                    <div class="more-overlay">
                      <span>+{thread.media.length - 6}</span>
                    </div>
                  {/if}
                </div>
              {/each}
            </div>
          {:else}
            <div class="media-slider">
              <div class="media-container">
                {#if isVideo(thread.media[currentMediaIndex].media_url)}
                  <video
                    src={thread.media[currentMediaIndex].media_url}
                    controls
                    class="thread-media"
                  >
                    <track kind="captions">
                  </video>
                {:else if isGIF(thread.media[currentMediaIndex].media_url)}
                  <div class="gif-container">
                    <img
                      src={thread.media[currentMediaIndex].media_url}
                      alt="GIF"
                      class="thread-media"
                    />
                    <div class="gif-indicator">GIF</div>
                  </div>
                {:else}
                  <img
                    src={thread.media[currentMediaIndex].media_url}
                    alt="Thread media"
                    class="thread-media"
                  />
                {/if}

                {#if hasMultipleMedia}
                  <button
                    class="nav-button prev-button"
                    type="button"
                    on:click|stopPropagation={prevMedia}
                    disabled={currentMediaIndex === 0}
                    aria-label="Previous image"
                  >
                    ←
                  </button>

                  <button
                    class="nav-button next-button"
                    type="button"
                    on:click|stopPropagation={nextMedia}
                    disabled={currentMediaIndex === thread.media.length - 1}
                    aria-label="Next image"
                  >
                    →
                  </button>

                  <div class="media-indicators">
                    {#each thread.media as media, index (index)}
                      <div class="media-indicator {index === currentMediaIndex ? "active" : ""}" aria-label={media.media_url}></div>
                    {/each}
                  </div>

                  <div class="media-counter">
                    {currentMediaIndex + 1}/{thread.media.length}
                  </div>
                {/if}
              </div>
            </div>
          {/if}
        {/if}

        {#if showActions}
          <div class="thread-actions">
            <div class="thread-action reply" on:click|stopPropagation={handleReply} role="button" tabindex="0" on:keydown={()=>{}}>
              <div class="action-icon">
                <svg viewBox="0 0 24 24" aria-hidden="true" class="icon-reply">
                  <g><path d="M1.751 10c0-4.42 3.584-8 8.005-8h4.366c4.49 0 8.129 3.64 8.129 8.13 0 2.96-1.607 5.68-4.196 7.11l-8.054 4.46v-3.69h-.067c-4.49.1-8.183-3.51-8.183-8.01zm8.005-6c-3.317 0-6.005 2.69-6.005 6 0 3.37 2.77 6.08 6.138 6.01l.351-.01h1.761v2.3l5.087-2.81c1.951-1.08 3.163-3.13 3.163-5.36 0-3.39-2.744-6.13-6.129-6.13H9.756z"></path></g>
                </svg>
              </div>
              <span class="action-count">{thread.replies_count}</span>
            </div>

            <div class="thread-action retweet {isRetweeted ? "active" : ""}" on:click|stopPropagation={handleRetweet} role="button" tabindex="0" on:keydown={()=>{}}>
              <div class="action-icon">
                <svg viewBox="0 0 24 24" aria-hidden="true" class="icon-retweet">
                  <g><path d="M4.5 3.88l4.432 4.14-1.364 1.46L5.5 7.55V16c0 1.1.896 2 2 2H13v2H7.5c-2.209 0-4-1.79-4-4V7.55L1.432 9.48.068 8.02 4.5 3.88zM16.5 6H11V4h5.5c2.209 0 4 1.79 4 4v8.45l2.068-1.93 1.364 1.46-4.432 4.14-4.432-4.14 1.364-1.46 2.068 1.93V8c0-1.1-.896-2-2-2z"></path></g>
                </svg>
              </div>
              <span class="action-count">{thread.retweets_count}</span>
            </div>

            <div class="thread-action like {isLiked ? "active" : ""}" on:click|stopPropagation={handleLike} role="button" tabindex="0" on:keydown={()=>{}}>
              <div class="action-icon">
                <svg viewBox="0 0 24 24" aria-hidden="true" class="icon-like">
                  <g>{#if isLiked}
                    <path d="M16.697 5.5c-1.222-.06-2.679.51-3.89 2.16l-.805 1.09-.806-1.09C9.984 6.01 8.526 5.44 7.304 5.5c-1.243.07-2.349.78-2.91 1.91-.552 1.12-.633 2.78.479 4.82 1.074 1.97 3.257 4.27 7.129 6.61 3.87-2.34 6.052-4.64 7.126-6.61 1.111-2.04 1.03-3.7.477-4.82-.561-1.13-1.666-1.84-2.908-1.91zm4.187 7.69c-1.351 2.48-4.001 5.12-8.379 7.67l-.503.3-.504-.3c-4.379-2.55-7.029-5.19-8.382-7.67-1.36-2.5-1.41-4.86-.514-6.67.887-1.79 2.647-2.91 4.601-3.01 1.651-.09 3.368.56 4.798 2.01 1.429-1.45 3.146-2.1 4.796-2.01 1.954.1 3.714 1.22 4.601 3.01.896 1.81.846 4.17-.514 6.67z"></path>
                  {:else}
                    <path d="M16.697 5.5c-1.222-.06-2.679.51-3.89 2.16l-.805 1.09-.806-1.09C9.984 6.01 8.526 5.44 7.304 5.5c-1.243.07-2.349.78-2.91 1.91-.552 1.12-.633 2.78.479 4.82 1.074 1.97 3.257 4.27 7.129 6.61 3.87-2.34 6.052-4.64 7.126-6.61 1.111-2.04 1.03-3.7.477-4.82-.561-1.13-1.666-1.84-2.908-1.91zm4.187 7.69c-1.351 2.48-4.001 5.12-8.379 7.67l-.503.3-.504-.3c-4.379-2.55-7.029-5.19-8.382-7.67-1.36-2.5-1.41-4.86-.514-6.67.887-1.79 2.647-2.91 4.601-3.01 1.651-.09 3.368.56 4.798 2.01 1.429-1.45 3.146-2.1 4.796-2.01 1.954.1 3.714 1.22 4.601 3.01.896 1.81.846 4.17-.514 6.67z"></path>
                  {/if}</g>
                </svg>
              </div>
              <span class="action-count">{thread.likes_count}</span>
            </div>

            <div class="thread-action view">
              <div class="action-icon">
                <svg viewBox="0 0 24 24" aria-hidden="true" class="icon-view">
                  <g><path d="M8.75 21V3h2v18h-2zM18 21V8.5h2V21h-2zM4 21l.004-10h2L6 21H4zm9.248 0v-7h2v7h-2z"></path></g>
                </svg>
              </div>
              <span class="action-count">{thread.views_count}</span>
            </div>

            <div class="thread-action bookmark {isBookmarked ? "active" : ""}" on:click|stopPropagation={handleBookmark} role="button" tabindex="0" on:keydown={()=>{}}>
              <div class="action-icon">
                <svg viewBox="0 0 24 24" aria-hidden="true" class="icon-bookmark">
                  <g>
                    {#if isBookmarked}
                      <path d="M4 4.5C4 3.12 5.119 2 6.5 2h11C18.881 2 20 3.12 20 4.5v18.44l-8-5.71-8 5.71V4.5z"></path>
                    {:else}
                      <path d="M4 4.5C4 3.12 5.119 2 6.5 2h11C18.881 2 20 3.12 20 4.5v18.44l-8-5.71-8 5.71V4.5zM6.5 4c-.276 0-.5.22-.5.5v14.56l6-4.29 6 4.29V4.5c0-.28-.224-.5-.5-.5h-11z"></path>
                    {/if}
                  </g>
                </svg>
              </div>
            </div>

          </div>
        {/if}
      </div>
    </div>
  </div>
</div>

<style>
  .thread {
    display: flex;
    padding: 14px 16px;
    border-bottom: 1px solid var(--border-color, #eff3f4);
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .thread:hover {
    background-color: var(--hover-bg, rgba(0, 0, 0, 0.03));
  }

  .reposted-indicator {
    display: flex;
    align-items: center;
    margin-bottom: 8px;
    color: var(--text-secondary, #536471);
    font-size: 14px;
  }

  .reposted-icon {
    margin-right: 4px;
  }

  .thread-avatar {
    margin-right: 12px;
    flex-shrink: 0;
  }

  .avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    background-color: var(--bg-secondary, #f7f9fa);
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: bold;
    color: var(--text-primary, #0f1419);
    font-size: 18px;
    border: 1px solid var(--border-color, #eff3f4);
  }


  .thread-content-wrapper {
    display: flex;
    flex: 1;
    min-width: 0;
  }

  .thread-content {
    flex: 1;
    min-width: 0;
  }

  .thread-header {
    display: flex;
    justify-content: space-between;
    margin-bottom: 2px;
  }

  .thread-user-info {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
  }

  .thread-username {
    font-weight: 700;
    margin-right: 2px;
    color: var(--text-primary, #0f1419);
    font-size: 15px;
    overflow: hidden;
    text-overflow: ellipsis;
    max-width: 100%;
  }

  .thread-handle,
  .thread-time {
    color: var(--text-secondary, #536471);
    margin-right: 4px;
    font-size: 14px;
  }

  .thread-menu {
    color: var(--text-secondary, #536471);
    cursor: pointer;
    position: relative;
  }

  .dots {
    padding: 0 5px;
    border-radius: 50%;
    width: 30px;
    height: 30px;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: background-color 0.2s;
  }

  .dots:hover {
    background-color: var(--hover-bg, rgba(29, 155, 240, 0.1));
    color: var(--accent-color, #1d9bf0);
  }

  .menu-dropdown {
    position: absolute;
    right: 0;
    top: 30px;
    background: var(--bg-primary, white);
    border-radius: 12px;
    box-shadow: 0 0 10px rgba(0, 0, 0, 0.2);
    z-index: 10;
    min-width: 260px;
    display: block;
    border: 1px solid var(--border-color, #eff3f4);
  }

  @media (max-width: 480px) {
    .menu-dropdown {
      min-width: 200px;
      right: -10px;
    }
  }

  .menu-item {
    padding: 12px 16px;
    font-size: 15px;
    text-align: left;
    border-bottom: 1px solid var(--border-color, #eff3f4);
    color: var(--text-primary, #0f1419);
    transition: background-color 0.2s;
  }

  .menu-item:last-child {
    border-bottom: none;
  }

  .menu-item:hover {
    background-color: var(--hover-bg, rgba(0, 0, 0, 0.03));
  }

  .thread-text {
    margin-bottom: 12px;
    white-space: pre-line;
    color: var(--text-primary, #0f1419);
    text-align: left;
    font-size: 15px;
    line-height: 1.4;
  }

  .thread-category {
    margin-bottom: 12px;
  }

  .category-tag {
    display: inline-block;
    background-color: var(--bg-secondary, #f7f9fa);
    color: var(--text-primary, #0f1419);
    font-size: 13px;
    padding: 4px 8px;
    border-radius: 12px;
    font-weight: 500;
  }

  .media-slider {
    margin-bottom: 12px;
    position: relative;
    width: 100%;
  }

  .media-container {
    position: relative;
    width: 100%;
    border-radius: 16px;
    overflow: hidden;
    border: 1px solid var(--border-color, #eff3f4);
  }

  .thread-media {
    width: 100%;
    height: auto;
    border-radius: 16px;
    object-fit: cover;
    display: block;
    max-height: 300px;
  }

  .media-grid {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    grid-gap: 2px;
    margin-bottom: 12px;
    border-radius: 16px;
    overflow: hidden;
    border: 1px solid var(--border-color, #eff3f4);
  }

  .grid-item {
    position: relative;
    aspect-ratio: 1/1;
    overflow: hidden;
    cursor: pointer;
  }

  .grid-item-1 {
    grid-column: span 3;
    aspect-ratio: 16/9;
  }

  .grid-item-2 {
    grid-column: span 3 / span 1.5;
  }

  .media-content {
    width: 100%;
    height: 100%;
    object-fit: cover;
    transition: transform 0.3s ease;
  }

  video.media-content {
    object-fit: contain;
    background: #000;
  }

  .grid-item:hover .media-content {
    transform: scale(1.05);
  }

  .more-overlay {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background: rgba(0, 0, 0, 0.5);
    display: flex;
    justify-content: center;
    align-items: center;
    color: white;
    font-size: 24px;
    font-weight: bold;
  }

  .media-overlay {
    position: absolute;
    padding: 4px 8px;
    border-radius: 4px;
  }

  .video-indicator {
    bottom: 8px;
    left: 8px;
    background-color: rgba(0, 0, 0, 0.6);
  }

  .video-indicator svg {
    width: 20px;
    height: 20px;
  }

  .gif-indicator {
    bottom: 8px;
    left: 8px;
    background-color: rgba(0, 0, 0, 0.6);
    color: white;
    font-weight: bold;
    font-size: 14px;
  }

  .gif-container {
    position: relative;
  }

  .nav-button {
    position: absolute;
    top: 50%;
    transform: translateY(-50%);
    background: rgba(15, 20, 25, 0.75);
    border: none;
    border-radius: 50%;
    width: 32px;
    height: 32px;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: background 0.2s;
    z-index: 10;
    color: white;
  }

  .nav-button:hover {
    background: rgba(15, 20, 25, 0.9);
  }

  .nav-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .prev-button {
    left: 10px;
  }

  .next-button {
    right: 10px;
  }

  .media-indicators {
    position: absolute;
    bottom: 16px;
    left: 0;
    right: 0;
    display: flex;
    justify-content: center;
    gap: 4px;
    z-index: 5;
  }

  .media-indicator {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: rgba(255, 255, 255, 0.4);
    transition: all 0.2s;
  }

  .media-indicator.active {
    background: rgba(255, 255, 255, 1);
    width: 8px;
    height: 8px;
  }

  .media-counter {
    position: absolute;
    top: 10px;
    right: 10px;
    background: rgba(0, 0, 0, 0.6);
    color: white;
    border-radius: 12px;
    padding: 2px 6px;
    font-size: 12px;
  }

  .thread-actions {
    display: flex;
    justify-content: space-between;
    color: var(--text-secondary, #536471);
    max-width: 425px;
    margin-top: 8px;
  }

  .thread-action {
    display: flex;
    align-items: center;
    font-size: 13px;
    cursor: pointer;
    transition: color 0.2s;
    gap: 4px;
  }

  .action-icon {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 35px;
    height: 35px;
    border-radius: 50%;
    transition: background-color 0.2s;
  }

  .thread-action:hover .action-icon {
    background-color: rgba(29, 155, 240, 0.1);
  }

  .thread-action.reply:hover {
    color: rgb(29, 155, 240);
  }

  .thread-action.retweet:hover {
    color: rgb(0, 186, 124);
  }

  .thread-action.retweet.active {
    color: rgb(0, 186, 124);
  }

  .thread-action.like:hover {
    color: rgb(249, 24, 128);
  }

  .thread-action.like.active {
    color: rgb(249, 24, 128);
  }

  .thread-action.bookmark:hover {
    color: rgb(255, 196, 0);
  }

  .thread-action.bookmark.active {
    color: rgb(255, 196, 0);
  }

  .thread-action.reply:hover .action-icon {
    background-color: rgba(29, 155, 240, 0.1);
  }

  .thread-action.retweet:hover .action-icon {
    background-color: rgba(0, 186, 124, 0.1);
  }

  .thread-action.like:hover .action-icon {
    background-color: rgba(249, 24, 128, 0.1);
  }

  .thread-action.bookmark:hover .action-icon {
    background-color: rgba(255, 196, 0, 0.1);
  }

  .action-count {
    font-size: 13px;
  }

  svg {
    width: 18px;
    height: 18px;
    fill: currentColor;
  }

  .icon-reply, .icon-retweet, .icon-like, .icon-view, .icon-share, .icon-bookmark {
    display: block;
  }
</style>
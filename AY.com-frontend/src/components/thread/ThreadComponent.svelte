<script lang="ts">
  import { link, navigate } from "svelte-routing";
  import type { Thread, User } from "../../lib/interface/interfaces";
  import { formatTimestamp } from "../../utils/helper";
  import { thread as threadApi } from "../../lib/api/thread";
  import { onMount, onDestroy, createEventDispatcher } from "svelte";
  import Avatar from "../Avatar.svelte";
  import Icon from "../Icon.svelte";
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
    isMenuOpen = false;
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

  function openThread(event: MouseEvent) {
    if ((event.target as Element).closest("video")) return;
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

<!-- The card opens on a click anywhere. Keyboard users reach the same page through the time link. -->
<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<article class="thread" id={"thread-" + thread.thread_id} on:click={openThread}>
  {#if isReposted}
    <p class="note"><Icon name="repost" size={16} /> Reposted</p>
  {/if}
  {#if thread?.is_advertisement}
    <p class="note">Advertisement</p>
  {/if}

  <header>
    <button type="button" class="person" on:click={(event) => {navigateToViewProfile(event, thread.user?.user_id);}}>
      <Avatar src={thread.user?.profile_picture_url} name={thread.user?.name || "??"} />
      <span class="person-text">
        <span class="person-name">
          <span class="name">{thread.user?.name || "Unknown User"}</span>
          {#if thread.user?.is_verified}
            <VerifiedBadge size="small" />
          {/if}
        </span>
        <span class="person-sub">@{thread.user?.username || "unknown"}</span>
      </span>
    </button>

    <a class="time" href="/threadReplies/{thread.thread_id}" use:link on:click|stopPropagation>{formatTimestamp(thread.created_at)}</a>

    {#if !compact && isUserCanEdit}
      <div class="thread-menu">
        <button type="button" class="icon-btn" on:click={toggleMenu} aria-label="Post options" aria-expanded={isMenuOpen}>
          <Icon name="dots" size={20} />
        </button>
        {#if isMenuOpen}
          <div class="menu-dropdown">
            <button type="button" on:click|stopPropagation={togglePin}><Icon name="pin" size={18} /> {thread.is_pinned ? "Unpin" : "Pin"}</button>
            <button type="button" class="delete" on:click={handleThreadDelete}><Icon name="close" size={18} /> Delete</button>
          </div>
        {/if}
      </div>
    {/if}
  </header>

  {#if thread.content}
    <p class="thread-text">{thread.content}</p>
  {/if}

  {#if thread.categories}
    <div class="tags">
      {#each thread.categories as category, i (i)}
        <span class="tag">{category.name}</span>
      {/each}
    </div>
  {/if}

  {#if showImages && thread.media && thread.media.length > 0}
    {#if thread.media.length > 2}
      <div class="media-grid">
        {#each thread.media.slice(0, 6) as media, i (i)}
          <div class="grid-item">
            {#if isVideo(media.media_url)}
              <!-- svelte-ignore a11y_media_has_caption -->
              <video src={media.media_url} preload="metadata"></video>
            {:else}
              <img src={media.media_url} alt="Attachment {i + 1} from {thread.user?.name}" />
              {#if isGIF(media.media_url)}
                <span class="media-label">GIF</span>
              {/if}
            {/if}
            <button type="button" class="grid-open" aria-label="Open attachment {i + 1}" on:click={(e) => navigateToThread(e, i)}>
              {#if i === 5 && thread.media.length > 6}+{thread.media.length - 6}{/if}
            </button>
          </div>
        {/each}
      </div>
    {:else}
      <div class="media-frame">
        {#if isVideo(thread.media[currentMediaIndex].media_url)}
          <video src={thread.media[currentMediaIndex].media_url} controls>
            <track kind="captions">
          </video>
        {:else}
          <img src={thread.media[currentMediaIndex].media_url} alt="Attachment from {thread.user?.name}" />
          {#if isGIF(thread.media[currentMediaIndex].media_url)}
            <span class="media-label">GIF</span>
          {/if}
        {/if}

        {#if hasMultipleMedia}
          <div class="media-nav">
            <button type="button" on:click|stopPropagation={prevMedia} disabled={currentMediaIndex === 0} aria-label="Previous image"><Icon name="left" size={20} /></button>
            <span>{currentMediaIndex + 1}/{thread.media.length}</span>
            <button type="button" on:click|stopPropagation={nextMedia} disabled={currentMediaIndex === thread.media.length - 1} aria-label="Next image"><Icon name="right" size={20} /></button>
          </div>
        {/if}
      </div>
    {/if}
  {/if}

  {#if showActions}
    <footer>
      <button type="button" class="act" on:click|stopPropagation={handleReply}>
        <Icon name="message" size={20} /><span class="count">{thread.replies_count}</span><span class="word">{thread.replies_count === 1 ? "reply" : "replies"}</span>
      </button>
      <button type="button" class="act repost" class:active={isRetweeted} aria-pressed={isRetweeted} on:click|stopPropagation={handleRetweet}>
        <Icon name="repost" size={20} /><span class="count">{thread.retweets_count}</span><span class="word">{thread.retweets_count === 1 ? "repost" : "reposts"}</span>
      </button>
      <button type="button" class="act like" class:active={isLiked} aria-pressed={isLiked} on:click|stopPropagation={handleLike}>
        <Icon name="heart" size={20} filled={isLiked} /><span class="count">{thread.likes_count}</span><span class="word">{thread.likes_count === 1 ? "like" : "likes"}</span>
      </button>
      <span class="act views">
        <Icon name="eye" size={20} /><span class="count">{thread.views_count}</span><span class="word">{thread.views_count === 1 ? "view" : "views"}</span>
      </span>
      <button type="button" class="act save" class:active={isBookmarked} aria-pressed={isBookmarked} on:click|stopPropagation={handleBookmark}>
        <Icon name="bookmark" size={20} filled={isBookmarked} /><span class="word">{isBookmarked ? "Saved" : "Save"}</span>
      </button>
    </footer>
  {/if}
</article>

<style>
  .thread {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--s3);
    padding: var(--s4) 20px 0;
    border: 1px solid var(--border-color);
    border-radius: var(--r2);
    background: var(--bg-primary);
    container-type: inline-size;
    cursor: pointer;
    transition: border-color var(--press);
  }

  .thread:hover {
    border-color: var(--border-strong);
  }

  .note {
    display: flex;
    align-items: center;
    gap: var(--s2);
    color: var(--text-secondary);
    font-weight: 600;
    font-size: var(--t-xs);
  }

  header {
    display: flex;
    align-items: flex-start;
    gap: var(--s3);
  }

  .person {
    flex: 1;
  }

  .name {
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .time {
    flex: none;
    margin: -10px 0;
    padding: 12px 0;
    color: var(--text-secondary);
    font-size: var(--t-sm);
    text-decoration: none;
  }

  .time:hover {
    color: var(--text-primary);
    text-decoration: underline;
  }

  .thread-menu {
    position: relative;
    margin: -8px -10px 0 0;
  }

  .menu-dropdown {
    position: absolute;
    top: 100%;
    right: 0;
    z-index: 10;
    min-width: 160px;
    padding: 6px;
    border: 1px solid var(--border-color);
    border-radius: var(--r2);
    background: var(--bg-primary);
    box-shadow: var(--shadow-lift);
  }

  .menu-dropdown button {
    display: flex;
    align-items: center;
    gap: var(--s3);
    width: 100%;
    min-height: 44px;
    padding: 0 var(--s3);
    border-radius: var(--r1);
    font-weight: 600;
    font-size: 0.9375rem;
  }

  .menu-dropdown button:hover {
    background: var(--hover-bg);
  }

  .menu-dropdown button:active {
    background: var(--border-color);
  }

  .menu-dropdown .delete {
    color: var(--error-color);
  }

  .thread-text {
    font-size: var(--t-md);
    line-height: 1.5;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    text-wrap: pretty;
  }

  .tags {
    display: flex;
    flex-wrap: wrap;
    gap: var(--s1) var(--s4);
  }

  /* Pictures run to the edges of the card */
  .media-frame,
  .media-grid {
    position: relative;
    margin: var(--s1) -20px 0;
    background: var(--bg-secondary);
  }

  .media-frame img,
  .media-frame video {
    width: 100%;
    aspect-ratio: 16 / 9;
    object-fit: cover;
  }

  .media-grid {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 2px;
  }

  .grid-item {
    position: relative;
  }

  .grid-item img,
  .grid-item video {
    width: 100%;
    aspect-ratio: 1;
    object-fit: cover;
  }

  .grid-open {
    position: absolute;
    inset: 0;
    width: 100%;
    color: #fff;
    font-weight: 700;
    font-size: var(--t-lg);
    text-align: center;
  }

  .grid-open:not(:empty) {
    background: rgb(4 7 10 / 0.62);
  }

  .grid-open:focus-visible {
    outline-offset: -4px;
  }

  .media-label,
  .media-nav {
    position: absolute;
    border-radius: var(--r1);
    background: #0b0d10;
    color: #fff;
    font-weight: 600;
    font-size: var(--t-xs);
  }

  .media-label {
    bottom: var(--s3);
    left: var(--s3);
    padding: 2px 8px;
  }

  .media-nav {
    right: var(--s3);
    bottom: var(--s3);
    display: flex;
    align-items: center;
  }

  .media-nav button {
    display: grid;
    place-items: center;
    width: 44px;
    height: var(--tap);
  }

  .media-nav button:hover:not(:disabled) {
    color: #1da1f2;
  }

  .media-nav button:active:not(:disabled) {
    background: #2a3138;
  }

  .media-nav button:focus-visible {
    outline-color: #1da1f2;
    outline-offset: -3px;
  }

  .media-nav button:disabled {
    color: #7d8994;
  }

  footer {
    display: flex;
    gap: var(--s1);
    margin: 0 -10px;
    padding: 2px 0;
    border-top: 1px solid var(--border-color);
  }

  .media-frame + footer,
  .media-grid + footer {
    margin-top: calc(-1 * var(--s3));
    border-top: 0;
    padding-top: 6px;
  }

  .act {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    min-height: 44px;
    padding: 0 10px;
    border-radius: var(--r2);
    color: var(--text-secondary);
    font-size: var(--t-sm);
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }

  .count {
    color: var(--text-primary);
    font-weight: 700;
  }

  button.act:hover {
    background: var(--hover-bg);
    color: var(--text-primary);
  }

  button.act:active {
    background: var(--border-color);
  }

  .views {
    cursor: inherit;
  }

  .save {
    margin-left: auto;
  }

  .act.active,
  .act.active .count {
    color: var(--accent-color);
  }

  .act.like.active,
  .act.like.active .count {
    color: var(--error-color);
  }

  .act.repost.active,
  .act.repost.active .count {
    color: var(--success-color);
  }

  @media (prefers-reduced-motion: no-preference) {
    /* The mark answers the press before the server does */
    .act.active :global(svg) {
      animation: stamp 180ms ease-out;
    }

    @keyframes stamp {
      from {
        transform: scale(0.7);
      }
    }
  }

  @container (max-width: 520px) {
    .word {
      position: absolute;
      width: 1px;
      height: 1px;
      overflow: hidden;
      clip-path: inset(50%);
    }

    footer {
      justify-content: space-between;
      gap: 0;
    }

    .act {
      min-width: 44px;
      padding: 0 8px;
    }

    .save {
      margin-left: 0;
    }
  }

  @media (max-width: 700px) {
    .thread {
      padding: var(--s3) var(--s4) 0;
    }

    .media-frame,
    .media-grid {
      margin-inline: calc(-1 * var(--s4));
    }

    .thread-text {
      font-size: 1.0625rem;
    }
  }
</style>

<script lang="ts">
  import { onMount } from "svelte";
  import { thread } from "../../lib/api/thread";
  import type { Thread, User } from "../../lib/interface/interfaces";
  import ThreadComposer from "../thread/ThreadComposer.svelte";
  import ThreadComponent from "../thread/ThreadComponent.svelte";
  import ThreadSkeleton from "../thread/ThreadSkeleton.svelte";
  import StateMessage from "../StateMessage.svelte";
  import type { ResponseFormat } from "../../utils/payload";

  export let user: User;

  let threads: Thread[] = [];
  let activeTab: "forYou" | "following" = "forYou";
  let page = 1;
  const pageSize = 5;
  let loading = false;
  let initialLoading = true;
  let hasMore = true;
  let failed = false;
  let contentColumnElement: HTMLElement | null = null;
  let isScrolling = false;
  let scrollTimeout: ReturnType<typeof setTimeout> | null = null;

  async function fetchThreads(tab: "forYou" | "following", resetPage = true): Promise<void> {
    if (resetPage) {
      page = 1;
      threads = [];
      hasMore = true;
      initialLoading = true;
    }

    loading = true;
    failed = false;

    try {
      let res : ResponseFormat;
      if (tab === "following") {
        res = await thread.getFollowingThreads(page, pageSize);
      } else {
        res = await thread.getPaginatedThreads(page, pageSize);
      }

      if (res.success && res.data) {
        const newThreads = (res.data.threads || []) as Thread[];
        if (resetPage) {
          threads = newThreads;
        } else {
          threads = [...threads, ...newThreads];
        }

        hasMore = res.data.has_more === true;
        if (newThreads.length < pageSize) {
          hasMore = false;
        }
      } else {
        hasMore = false;
        failed = !res.success;
      }
    } catch (error) {
      failed = true;
      console.error("Failed to fetch threads:", error);
      hasMore = false;
    } finally {
      loading = false;
      initialLoading = false;
    }
  }

  function handleScroll() {
    if (loading || !hasMore || isScrolling || !contentColumnElement) return;

    const { scrollTop, scrollHeight, clientHeight } = contentColumnElement;
    const distanceFromBottom = scrollHeight - (scrollTop + clientHeight);

    if (distanceFromBottom < 300) {
      isScrolling = true;

      if (scrollTimeout) clearTimeout(scrollTimeout);

      scrollTimeout = setTimeout(async () => {
        page++;
        await fetchThreads(activeTab, false);
        isScrolling = false;
      }, 300);
    }
  }

  function switchTab(tab: "forYou" | "following") {
    if (activeTab !== tab) {
      activeTab = tab;
      fetchThreads(tab);

      if (contentColumnElement) {
        contentColumnElement.scrollTop = 0;
      }
    }
  }

  function handleNewThread(event: CustomEvent) {
    const newThread = event.detail;
    if (newThread) {
      threads = [newThread, ...threads];
    }
  }

  onMount(() => {
    contentColumnElement = document.querySelector(".content-column");

    if (contentColumnElement) {
      contentColumnElement.addEventListener("scroll", handleScroll);

      fetchThreads(activeTab).then(() => {
        setTimeout(() => {
          if (contentColumnElement &&
              contentColumnElement.scrollHeight <= contentColumnElement.clientHeight &&
              hasMore && !loading) {
            page++;
            fetchThreads(activeTab, false);
          }
        }, 300);
      });

      return () => {
        contentColumnElement?.removeEventListener("scroll", handleScroll);
        if (scrollTimeout) clearTimeout(scrollTimeout);
      };
    } else {
      fetchThreads(activeTab);
    }
  });
</script>

<main>
  <div class="page-head">
    <div class="page-title">
      <h1>Home</h1>
    </div>
    <div class="tabs">
      <button type="button" class="tab" class:active={activeTab === "forYou"} aria-pressed={activeTab === "forYou"} on:click={() => switchTab("forYou")}>Everyone</button>
      <button type="button" class="tab" class:active={activeTab === "following"} aria-pressed={activeTab === "following"} on:click={() => switchTab("following")}>Following</button>
    </div>
  </div>

  <ThreadComposer {user} parentThreadId={null} on:threadCreated={handleNewThread} />

  {#if initialLoading}
    <p class="sr-only" role="status">Loading posts...</p>
    <div class="stack">
      <ThreadSkeleton />
      <ThreadSkeleton compact />
      <ThreadSkeleton compact />
    </div>
  {:else if failed && threads.length === 0}
    <StateMessage error title="The feed could not be loaded" text="The server did not answer as expected. Your own posts are not lost." action="Try again" on:action={() => fetchThreads(activeTab)} />
  {:else if threads.length === 0}
    {#if activeTab === "following"}
      <StateMessage title="Nothing here yet" text="Posts from people that you follow appear here. Follow somebody from their profile." />
    {:else}
      <StateMessage title="No posts yet" text="Write the first one above." />
    {/if}
  {:else}
    <div class="stack">
      {#each threads as thread, index (index)}
        {#if thread.parent_thread_id == null || thread.is_reposted}
          <ThreadComponent {thread} {user} compact={true} />
        {/if}
      {/each}

      {#if loading && hasMore}
        <ThreadSkeleton compact={true} />
      {/if}

      {#if !hasMore}
        <p class="end">That is everything for now.</p>
      {/if}
    </div>
  {/if}
</main>

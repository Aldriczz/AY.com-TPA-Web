<script lang="ts">
  import { onMount } from "svelte";
  import { thread } from "../../lib/api/thread";
  import type { Thread, User } from "../../lib/interface/interfaces";
  import ThreadComposer from "../thread/ThreadComposer.svelte";
  import ThreadComponent from "../thread/ThreadComponent.svelte";
  import ThreadSkeleton from "../thread/ThreadSkeleton.svelte";
  import type { ResponseFormat } from "../../utils/payload";

  export let user: User;

  let threads: Thread[] = [];
  let activeTab: "forYou" | "following" = "forYou";
  let page = 1;
  const pageSize = 5;
  let loading = false;
  let initialLoading = true;
  let hasMore = true;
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

    try {
      let res : ResponseFormat;
      if (tab === "following") {
        res = await thread.getFollowingThreads(page, pageSize);
      } else {
        res = await thread.getPaginatedThreads(page, pageSize);
      }

      if (res.success && res.data) {
        const newThreads = res.data.threads as Thread[];
        if (resetPage) {
          threads = newThreads;
        } else {
          threads = [...threads, ...newThreads];
          console.log(`Added ${newThreads.length} new threads`);
        }

        hasMore = res.data.has_more === true;
        if (newThreads.length < pageSize) {
          hasMore = false;
        }
      } else {
        hasMore = false;
      }
    } catch (error : Error) {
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
            console.log("Content area not filled, loading more threads automatically");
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

<main class="home-container">
  <div class="tab-header">
    <div
      class="tab {activeTab === "forYou" ? "active" : ""}"
      on:click={() => switchTab("forYou")}
    >
      For you
    </div>
    <div
      class="tab {activeTab === "following" ? "active" : ""}"
      on:click={() => switchTab("following")}
    >
      Following
    </div>
  </div>

  <ThreadComposer {user} parentThreadId={null} on:threadCreated={handleNewThread} />

  {#if initialLoading}
    <div class="loading-container">
      <ThreadSkeleton />
      <ThreadSkeleton />
      <ThreadSkeleton />
    </div>
  {:else}
    <div class="threads-container">
      {#each threads as thread, index (index)}
        {#if thread.parent_thread_id == null || thread.is_reposted}
          <ThreadComponent {thread} {user} compact={true} />
        {/if}
      {/each}

      {#if loading && hasMore}
        <div class="loading-container">
          <ThreadSkeleton compact={true} />
          <ThreadSkeleton compact={true} />
        </div>
      {/if}

      {#if !hasMore && threads}
        <div class="end-message">
          <p>You're all caught up!</p>
        </div>
      {/if}

      {#if !loading && !threads}
        <div class="no-threads">
          <p>No threads available.</p>
        </div>
      {/if}
    </div>
  {/if}
</main>

<style>
  .home-container {
    width: 100%;
  }

  .tab-header {
    display: flex;
    border-bottom: 1px solid var(--border-color);
    position: sticky;
    top: 0;
    background-color: var(--bg-primary);
    z-index: 10;
  }

  .tab {
    flex: 1;
    text-align: center;
    padding: 16px 0;
    font-weight: bold;
    cursor: pointer;
    transition: background-color 0.2s;
    position: relative;
  }

  .tab:hover {
    background-color: var(--hover-color);
  }

  .tab.active::after {
    content: "";
    position: absolute;
    bottom: 0;
    left: 50%;
    transform: translateX(-50%);
    width: 70px;
    height: 4px;
    background-color: var(--primary-color);
    border-radius: 2px;
  }

  .loading-container {
    padding: 8px 0;
    animation: fadeIn 0.3s ease-in-out;
  }

  .threads-container {
    display: flex;
    flex-direction: column;
    width: 100%;
  }

  .end-message {
    text-align: center;
    padding: 20px;
    color: var(--text-secondary);
    font-size: 0.9em;
    border-top: 1px solid var(--border-color);
    margin-top: 10px;
  }

  .no-threads {
    text-align: center;
    padding: 40px 20px;
    color: var(--text-secondary);
  }

  @keyframes fadeIn {
    from { opacity: 0; }
    to { opacity: 1; }
  }
</style>
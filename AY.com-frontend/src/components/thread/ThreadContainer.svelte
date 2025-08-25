<script lang="ts">
  import { onMount, onDestroy, createEventDispatcher } from "svelte";
  import type { Thread, User } from "../../lib/interface/interfaces";
  import ThreadComponent from "./ThreadComponent.svelte";
    import ThreadSkeleton from "./ThreadSkeleton.svelte";

  const dispatch = createEventDispatcher();

  export let threads: Thread[] = [];
  export let user: User;
  export let loadMoreThreads: () => Promise<void>;
  export let hasMore: boolean = true;
  export let loading: boolean = false;
  export let isUserCanEdit: boolean = false;

  let isScrolling = false;
  let scrollTimeout: ReturnType<typeof setTimeout> | null = null;
  let contentContainer: HTMLElement | null = null;

  function handleThreadDeleted(event: CustomEvent) {
    const threadId = event.detail.threadId;
    threads = threads.filter(thread => thread.thread_id !== threadId);

    dispatch("threadDeleted", { threadId });
  }

  function handleScroll(event: Event) {
    if (loading || !hasMore || isScrolling) return;

    const scrollElement = event.target as HTMLElement;

    const { scrollTop, clientHeight, scrollHeight } = scrollElement;
    const distanceFromBottom = scrollHeight - (scrollTop + clientHeight);

    if (distanceFromBottom < 300) {
      isScrolling = true;

      loadMoreThreads()
        .finally(() => {
          if (scrollTimeout) clearTimeout(scrollTimeout);

          scrollTimeout = setTimeout(() => {
            isScrolling = false;
          }, 500);
        });
    }
  }

  onMount(() => {
    contentContainer = document.querySelector(".content-column");

    if (contentContainer) {
      contentContainer.addEventListener("scroll", handleScroll);
    } else {
      window.addEventListener("scroll", handleScroll);
    }
  });

  onDestroy(() => {
    if (contentContainer) {
      contentContainer.removeEventListener("scroll", handleScroll);
    } else {
      window.removeEventListener("scroll", handleScroll);
    }

    if (scrollTimeout) clearTimeout(scrollTimeout);
  });
</script>

<div class="threads-container">
  {#if threads.length > 0}
    {#each threads as thread, index (index)}
      {#if thread.parent_thread_id == null || thread.is_reposted}
        <ThreadComponent {thread} {user} {isUserCanEdit} on:threadDeleted={handleThreadDeleted} />
      {/if}
    {/each}

    {#if loading && hasMore}
      <div class="loading-container">
        <ThreadSkeleton />
        <ThreadSkeleton />
      </div>
    {/if}

    {#if !hasMore && threads.length > 0}
      <div class="end-message">
        <p>You're all caught up!</p>
      </div>
    {/if}
  {:else if !loading}
    <div class="no-threads">
      <p>No threads available.</p>
    </div>
  {/if}
</div>

<style>
  .threads-container {
    display: flex;
    flex-direction: column;
    width: 100%;
  }

  .loading-container {
    padding: 8px 0;
    animation: fadeIn 0.3s ease-in-out;
  }

  .end-message {
    text-align: center;
    padding: 20px;
    color: var(--text-secondary);
    font-size: 0.9em;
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
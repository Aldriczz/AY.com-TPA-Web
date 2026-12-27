<script lang="ts">
  import { onMount, onDestroy, createEventDispatcher } from "svelte";
  import type { Thread, User } from "../../lib/interface/interfaces";
  import StateMessage from "../StateMessage.svelte";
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

<div class="stack">
  {#if threads.length > 0}
    {#each threads as thread, index (index)}
      {#if thread.parent_thread_id == null || thread.is_reposted}
        <ThreadComponent {thread} {user} {isUserCanEdit} on:threadDeleted={handleThreadDeleted} />
      {/if}
    {/each}

    {#if loading && hasMore}
      <ThreadSkeleton />
    {/if}

    {#if !hasMore}
      <p class="end">That is everything for now.</p>
    {/if}
  {:else if !loading}
    <StateMessage title="No posts yet" text="New posts appear here." />
  {/if}
</div>

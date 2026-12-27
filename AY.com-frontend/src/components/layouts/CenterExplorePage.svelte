<script lang="ts">
    import { onMount } from "svelte";
    import { thread } from "../../lib/api/thread";
    import { userAPI } from "../../lib/api/user";
    import { community } from "../../lib/api/community";
    import type { Thread, User } from "../../lib/interface/interfaces";
    import type { Community } from "../../lib/interface/community";
    import Icon from "../Icon.svelte";
    import StateMessage from "../StateMessage.svelte";
    import ThreadComponent from "../thread/ThreadComponent.svelte";
    import ThreadSkeleton from "../thread/ThreadSkeleton.svelte";
    import CommunityComponent from "../community/CommunityComponent.svelte";
    import PeopleProfileComponent from "../profile/PeopleProfileComponent.svelte";
    import NormalThreadContainer from "../thread/NormalThreadContainer.svelte";

    import type { ResponseFormat } from "../../utils/payload";

    export let user: User;

    let searchQuery: string = "";
    let activeTab: "top" | "latest" | "people" | "media" | "communities" = "top";
    let page = 1;
    let pageSize = 25;
    const pageSizeOptions = [25, 30, 35];
    let loading = false;
    let initialLoading = true;
    let hasMore = true;
    let failed = false;
    let contentColumnElement: HTMLElement | null = null;
    let isScrolling = false;
    let scrollTimeout: ReturnType<typeof setTimeout> | null = null;
    let totalPages = 1;

    let threads: Thread[] = [];
    let latestThreads: Thread[] = [];
    let topProfiles: User[] = [];
    let peopleResults: User[] = [];
    let communitiesResults: Community[] = [];

    const tabs: { id: "top" | "latest" | "people" | "media" | "communities"; label: string }[] = [
        { id: "top", label: "Top" },
        { id: "latest", label: "Latest" },
        { id: "people", label: "People" },
        { id: "media", label: "Media" },
        { id: "communities", label: "Communities" },
    ];
    $: shownThreads = activeTab === "top" ? threads : latestThreads;
    $: resultCount = activeTab === "people" ? peopleResults.length : activeTab === "communities" ? communitiesResults.length : shownThreads.length;

    async function search(query: string): Promise<void> {
        searchQuery = query;
        initialLoading = true;
        page = 1;

        switch (activeTab) {
            case "top":
                await Promise.all([fetchTopProfiles(), fetchTopThreads()]);
                break;
            case "latest":
                await fetchLatestThreads();
                break;
            case "people":
                await fetchPeople();
                break;
            case "media":
                await fetchMediaContent();
                break;
            case "communities":
                await fetchCommunities();
                break;
        }

        initialLoading = false;
    }

    async function fetchTopProfiles(): Promise<void> {
        try {
            const res = await userAPI.getTopThreeUsersByFollowers();
            if (res.success && res.data) {
                topProfiles = res.data || [];
            } else {
                topProfiles = [];
            }
        } catch (error) {
            console.error("Failed to fetch top profiles:", error);
            topProfiles = [];
        }
        finally{
            initialLoading = false;
            loading = false;
        }
    }

    async function fetchTopThreads(resetPage = true): Promise<void> {
        if (resetPage) {
            page = 1;
            threads = [];
            hasMore = true;
        }

        loading = true;

        try {
            const res = await thread.searchThreads(searchQuery, page, pageSize);
            failed = !res.success;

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
            }
        } catch (error) {
            failed = true;
            console.error("Failed to fetch top threads:", error);
            hasMore = false;
        } finally {
            loading = false;
            initialLoading = false;
        }
    }

    async function fetchLatestThreads(resetPage = true): Promise<void> {
        if (resetPage) {
            page = 1;
            latestThreads = [];
            hasMore = true;
        }

        loading = true;

        try {
            const res = await thread.searchThreads(searchQuery, page, pageSize);
            failed = !res.success;

            if (res.success && res.data) {
                const newThreads = (res.data.threads || []) as Thread[];
                if (resetPage) {
                    latestThreads = newThreads;
                } else {
                    latestThreads = [...latestThreads, ...newThreads];
                }

                hasMore = res.data.has_more === true;
                if (newThreads.length < pageSize) {
                    hasMore = false;
                }
            } else {
                hasMore = false;
            }
        } catch (error) {
            failed = true;
            console.error("Failed to fetch latest threads:", error);
            hasMore = false;
        } finally {
            initialLoading = false;
            loading = false;
        }
    }

    async function fetchPeople(resetPage = true): Promise<void> {
        if (resetPage) {
            page = 1;
            peopleResults = [];
            hasMore = true;
        }

        loading = true;

        try {
            const res = await userAPI.searchUsers(searchQuery, page, pageSize);
            failed = !res.success;

            if (res.success && res.data) {
                const newUsers = (res.data.users || []) as User[];
                if (resetPage) {
                    peopleResults = newUsers;
                } else {
                    peopleResults = [...peopleResults, ...newUsers];
                }

                totalPages = res.data.total_pages || 1;
                hasMore = page < totalPages;
            } else {
                hasMore = false;
            }
        } catch (error) {
            failed = true;
            console.error("Failed to fetch people:", error);
            hasMore = false;
        } finally {
            loading = false;
        }
    }

    async function fetchMediaContent(resetPage = true): Promise<void> {
        if (resetPage) {
            page = 1;
            latestThreads = [];
            hasMore = true;
        }

        loading = true;

        try {
            const res = await thread.searchThreads(searchQuery, page, pageSize);
            failed = !res.success;
            if (res.success && res.data) {
                const newThreads = (res.data.threads || []) as Thread[];
                if (resetPage) {
                    latestThreads = newThreads;
                } else {
                    latestThreads = [...latestThreads, ...newThreads];
                }

                hasMore = res.data.has_more === true;
                if (newThreads.length < pageSize) {
                    hasMore = false;
                }
            } else {
                hasMore = false;
            }
        } catch (error) {
            failed = true;
            console.error("Failed to fetch media content:", error);
            hasMore = false;
        } finally {
            loading = false;
        }
    }

    async function fetchCommunities(resetPage = true): Promise<void> {
        if (resetPage) {
            page = 1;
            communitiesResults = [];
            hasMore = true;
        }

        loading = true;

        try {
            const res = await community.getAllCommunities(page, pageSize, "", searchQuery);
            failed = !res.success;

            if (res.success && res.data) {
                const newCommunities = (res.data.communities || []) as Community[];
                if (resetPage) {
                    communitiesResults = newCommunities;
                } else {
                    communitiesResults = [...communitiesResults, ...newCommunities];
                }

                totalPages = res.data.total_pages || 1;
                hasMore = page < totalPages;
            } else {
                hasMore = false;
            }
        } catch (error) {
            failed = true;
            console.error("Failed to fetch communities:", error);
            hasMore = false;
        } finally {
            loading = false;
        }
    }

    function changePage(newPage: number) {
        if (newPage >= 1 && newPage <= totalPages && newPage !== page) {
            page = newPage;
            loading = true;

            switch (activeTab) {
                case "people":
                    peopleResults = [];
                    fetchPeople(false);
                    break;
                case "communities":
                    communitiesResults = [];
                    fetchCommunities(false);
                    break;
                default:
                    break;
            }

            if (contentColumnElement) {
                contentColumnElement.scrollTop = 0;
            }
        }
    }
    function handleScroll() {
        if (loading || !hasMore || isScrolling || !contentColumnElement) return;

        if (activeTab === "communities") return;

        const { scrollTop, scrollHeight, clientHeight } = contentColumnElement;
        const distanceFromBottom = scrollHeight - (scrollTop + clientHeight);

        if (distanceFromBottom < 300) {
            isScrolling = true;

            if (scrollTimeout) clearTimeout(scrollTimeout);

            scrollTimeout = setTimeout(async () => {
                page++;

                switch (activeTab) {
                    case "top":
                        await fetchTopThreads(false);
                        break;
                    case "latest":
                        await fetchLatestThreads(false);
                        break;
                    case "people":
                        await fetchPeople(false);
                        break;
                    case "media":
                        await fetchMediaContent(false);
                        break;
                }

                isScrolling = false;
            }, 300);
        }
    }

    function switchTab(tab: "top" | "latest" | "people" | "media" | "communities") {
        if (activeTab !== tab) {
            activeTab = tab;
            page = 1;
            hasMore = true;
            initialLoading = true;

            switch (tab) {
                case "top":
                    Promise.all([fetchTopProfiles(), fetchTopThreads()]).then(() => {
                        initialLoading = false;
                    });
                    break;
                case "latest":
                    fetchLatestThreads().then(() => {
                        initialLoading = false;
                    });
                    break;
                case "people":
                    fetchPeople().then(() => {
                        initialLoading = false;
                    });
                    break;
                case "media":
                    fetchMediaContent().then(() => {
                        initialLoading = false;
                    });
                    break;
                case "communities":
                    fetchCommunities().then(() => {
                        initialLoading = false;
                    });
                    break;
            }

            if (contentColumnElement) {
                contentColumnElement.scrollTop = 0;
            }
        }
    }

    function handlePageSizeChange(newSize: number) {
        if (pageSize !== newSize) {
            pageSize = newSize;
            page = 1;
            switch (activeTab) {
                case "people":
                    fetchPeople();
                    break;
                case "communities":
                    fetchCommunities();
                    break;
                default:
                    break;
            }
        }
    }

    function viewAllProfiles() {
        activeTab = "people";
        fetchPeople();
    }

    function followUser(userId: string) {
        userAPI.followUser(user.user_id, userId)
            .then((res) => {
                if (res.success) {
                    const toggle = (profile: User) => profile.user_id === userId ? { ...profile, is_follow: !profile.is_follow } : profile;
                    peopleResults = peopleResults.map(toggle);
                    topProfiles = topProfiles.map(toggle);
                }
            })
            .catch(error => {
                console.error("Failed to follow user:", error);
            });
    }


    onMount(() => {
        contentColumnElement = document.querySelector(".content-column");

        if (contentColumnElement) {
            contentColumnElement.addEventListener("scroll", handleScroll);

            searchQuery = "";

            Promise.all([fetchTopProfiles(), fetchTopThreads()]).then(() => {
                setTimeout(() => {
                    if (contentColumnElement &&
                        contentColumnElement.scrollHeight <= contentColumnElement.clientHeight &&
                        hasMore && !loading) {
                        page++;
                        fetchTopThreads(false);
                    }
                }, 300);
            });

            return () => {
                contentColumnElement?.removeEventListener("scroll", handleScroll);
                if (scrollTimeout) clearTimeout(scrollTimeout);
            };
        } else {
            Promise.all([fetchTopProfiles(), fetchTopThreads()]);
        }
    });
</script>

<main>
  <div class="page-head">
    <div class="page-title">
      <h1>Explore</h1>
      <div class="finder">
        <label class="search">
          <Icon name="search" size={18} />
          <span class="sr-only">Search posts, people or communities</span>
          <input
            type="text"
            class="input"
            placeholder="Posts, people or communities"
            bind:value={searchQuery}
            on:keyup={(e) => {if (e.key === "Enter") search(searchQuery);}}
          />
        </label>
        <button type="button" class="btn primary" on:click={() => search(searchQuery)}>Search</button>
      </div>
    </div>
    <div class="tabs">
      {#each tabs as tab (tab.id)}
        <button type="button" class="tab" class:active={activeTab === tab.id} aria-pressed={activeTab === tab.id} on:click={() => switchTab(tab.id)}>{tab.label}</button>
      {/each}
    </div>
  </div>

  {#if initialLoading}
    <p class="sr-only" role="status">Loading results...</p>
    <div class="stack">
      <ThreadSkeleton />
      <ThreadSkeleton compact />
      <ThreadSkeleton compact />
    </div>
  {:else if failed && resultCount === 0}
    <StateMessage error title="Results could not be loaded" text="The server did not answer as expected." action="Try again" on:action={() => search(searchQuery)} />
  {:else if activeTab === "people"}
    {#if peopleResults.length > 0}
      <ul class="sheet rows people">
        {#each peopleResults as profile (profile.user_id)}
          <PeopleProfileComponent {user} profileUser={profile} onFollowClick={followUser} />
        {/each}
      </ul>
      <p class="end" role="status">{loading ? "Loading more people..." : hasMore ? "Scroll for more people." : "That is everybody."}</p>
      <div class="page-size">
        <span>Load at once</span>
        {#each pageSizeOptions as size (size)}
          <button type="button" class:active={pageSize === size} aria-pressed={pageSize === size} on:click={() => handlePageSizeChange(size)}>{size}</button>
        {/each}
      </div>
    {:else if !loading}
      <StateMessage title="Nobody found" text="Check the spelling or try the start of a name." />
    {/if}
  {:else if activeTab === "communities"}
    {#if communitiesResults.length > 0}
      <ul class="sheet communities">
        {#each communitiesResults as communityData (communityData.community_id)}
          <CommunityComponent {communityData} />
        {/each}
      </ul>
      {#if totalPages > 1}
        <div class="pager">
          <button type="button" class="btn small" on:click={() => changePage(page - 1)} disabled={page === 1}>Previous</button>
          <span>Page {page} of {totalPages}</span>
          <button type="button" class="btn small" on:click={() => changePage(page + 1)} disabled={page === totalPages}>Next</button>
        </div>
      {/if}
      <div class="page-size">
        <span>Per page</span>
        {#each pageSizeOptions as size (size)}
          <button type="button" class:active={pageSize === size} aria-pressed={pageSize === size} on:click={() => handlePageSizeChange(size)}>{size}</button>
        {/each}
      </div>
    {:else if !loading}
      <StateMessage title="No community found" text="Try another word." />
    {/if}
  {:else if activeTab === "media"}
    <NormalThreadContainer threads={latestThreads} {user} mediaOnly={true} {loading} />
  {:else}
    {#if activeTab === "top" && topProfiles.length > 0}
      <section aria-labelledby="most-followed">
        <div class="section-head">
          <h2 id="most-followed">Most followed</h2>
          <button type="button" class="link-btn" on:click={viewAllProfiles}>See all people</button>
        </div>
        <ul class="sheet rows people">
          {#each topProfiles as profile (profile.user_id)}
            <PeopleProfileComponent {user} profileUser={profile} showBio={false} onFollowClick={followUser} />
          {/each}
        </ul>
      </section>
    {/if}

    {#if activeTab === "top"}<h2 class="posts-title">Posts</h2>{/if}
    {#if shownThreads.length > 0}
      <div class="stack">
        {#each shownThreads as thread, i (i)}
          <ThreadComponent {thread} {user} compact={true} />
        {/each}
        {#if loading && hasMore}
          <ThreadSkeleton compact={true} />
        {/if}
        {#if !hasMore}
          <p class="end">That is everything for now.</p>
        {/if}
      </div>
    {:else if !loading}
      <StateMessage title="No posts found" text="Try another word, or look under People and Communities." />
    {/if}
  {/if}
</main>

<style>
  .finder {
    display: flex;
    flex: 0 1 420px;
    gap: var(--s2);
  }

  .finder .btn {
    min-height: 44px;
  }

  .people {
    padding: var(--s1) 20px;
  }

  .communities > :global(li + li) {
    border-top: 1px solid var(--border-color);
  }

  section {
    margin-bottom: var(--s5);
  }

  .section-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  h2 {
    font-size: var(--t-lg);
  }

  .posts-title {
    margin-bottom: var(--s3);
  }

  .page-size {
    margin-top: var(--s2);
  }

  @media (max-width: 700px) {
    .finder {
      flex: 1 0 100%;
    }

    .people {
      padding-inline: var(--s4);
    }
  }
</style>

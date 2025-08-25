<script lang="ts">
    import { onMount } from "svelte";
    import { thread } from "../../lib/api/thread";
    import { userAPI } from "../../lib/api/user";
    import { community } from "../../lib/api/community";
    import type { Thread, User } from "../../lib/interface/interfaces";
    import type { Community } from "../../lib/interface/community";
    import ThreadComposer from "../thread/ThreadComposer.svelte";
    import ThreadComponent from "../thread/ThreadComponent.svelte";
    import ThreadSkeleton from "../thread/ThreadSkeleton.svelte";
    import CommunityContainer from "../community/CommunityContainer.svelte";
    import NormalThreadContainer from "../thread/NormalThreadContainer.svelte";
    import { navigate } from "svelte-routing";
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
    let contentColumnElement: HTMLElement | null = null;
    let isScrolling = false;
    let scrollTimeout: ReturnType<typeof setTimeout> | null = null;
    let totalPages = 1;

    let threads: Thread[] = [];
    let latestThreads: Thread[] = [];
    let mediaThreads: Thread[] = [];
    let topProfiles: User[] = [];
    let peopleResults: User[] = [];
    let communitiesResults: Community[] = [];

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

            if (res.success && res.data) {
                const newThreads = res.data.threads as Thread[];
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

            if (res.success && res.data) {
                const newThreads = res.data.threads as Thread[];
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

            if (res.success && res.data) {
                const newUsers = res.data.users as User[];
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
            console.error("Failed to fetch people:", error);
            hasMore = false;
        } finally {
            loading = false;
        }
    }

    async function fetchMediaContent(resetPage = true): Promise<void> {
        if (resetPage) {
            page = 1;
            mediaThreads = [];
            hasMore = true;
        }

        loading = true;

        try {
            const res = await thread.searchThreads(searchQuery, page, pageSize);
            if (res.success && res.data) {
                const newThreads = res.data.threads as Thread[];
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

            if (res.success && res.data) {
                const newCommunities = res.data.communities as Community[];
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
                    fetchPeople(true);
                    break;
                case "communities":
                    fetchCommunities(true);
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
                     peopleResults = peopleResults.map(profile => {
                        if (profile.user_id === userId) {
                            return { ...profile, is_follow: true };
                        }
                        return profile;
                    });
                }
            })
            .catch(error => {
                console.error("Failed to follow user:", error);
            });
    }
    function requestToJoinCommunity(communityId: string) {
        community.createJoinRequest(communityId)
            .then((res) => {
                if (res.success) {
                    communitiesResults = communitiesResults.map(comm => {
                        if (comm.community_id === communityId) {
                            return {
                                ...comm,
                                requested_to_join: true,
                                is_requested: true
                            };
                        }
                        return comm;
                    });
                }
            })
            .catch(error => {
                console.error("Failed to request to join community:", error);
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

<main class="home-container">
    <div class="search-container">
        <input
            type="text"
            class="search-input"
            placeholder="Search for topics, people or communities"
            bind:value={searchQuery}
            on:keyup={(e) => {if (e.key === "Enter") search(searchQuery);}}
        />
        <button class="search-button" on:click={() => search(searchQuery)} type="button">
            <svg viewBox="0 0 24 24" aria-hidden="true" class="search-icon">
                <g><path d="M10.25 3.75c-3.59 0-6.5 2.91-6.5 6.5s2.91 6.5 6.5 6.5c1.795 0 3.419-.726 4.596-1.904 1.178-1.177 1.904-2.801 1.904-4.596 0-3.59-2.91-6.5-6.5-6.5zm-8.5 6.5c0-4.694 3.806-8.5 8.5-8.5s8.5 3.806 8.5 8.5c0 1.986-.682 3.815-1.824 5.262l4.781 4.781-1.414 1.414-4.781-4.781c-1.447 1.142-3.276 1.824-5.262 1.824-4.694 0-8.5-3.806-8.5-8.5z" fill="currentColor"></path></g>
            </svg>
        </button>
    </div>

    <div class="tab-header">
        <div
            class="tab {activeTab === "top" ? "active" : ""}"
            on:click={() => switchTab("top")}
        >
            Top
        </div>
        <div
            class="tab {activeTab === "latest" ? "active" : ""}"
            on:click={() => switchTab("latest")}
        >
            Latest
        </div>
        <div
            class="tab {activeTab === "people" ? "active" : ""}"
            on:click={() => switchTab("people")}
        >
            People
        </div>
        <div
            class="tab {activeTab === "media" ? "active" : ""}"
            on:click={() => switchTab("media")}
        >
            Media
        </div>
        <div
            class="tab {activeTab === "communities" ? "active" : ""}"
            on:click={() => switchTab("communities")}
        >
            Communities
        </div>
    </div>

    {#if initialLoading}
        <div class="loading-container">
            <ThreadSkeleton />
            <ThreadSkeleton />
            <ThreadSkeleton />
        </div>
    {:else}
        {#if activeTab === "top"}
            <div class="top-tab-container">
                {#if topProfiles}
                    <div class="profiles-section">
                        <div class="section-header">
                            <h3>People</h3>
                            <button type="button" class="view-all-button" on:click={viewAllProfiles}>View All</button>
                        </div>
                        <div class="profiles-container">
                            {#each topProfiles as profile, i (i)}
                                <div class="profile-card" on:click={() => navigate(`/profile/${profile.username}`)}>
                                    <img class="profile-picture" src={profile.profile_picture_url || "/default-avatar.png"} alt={profile.username} />
                                    <div class="profile-info">
                                        <div class="profile-name">{profile.name}</div>
                                        <div class="profile-username">@{profile.username}</div>
                                        <div class="profile-followers">{profile.follower_count || 0} followers</div>
                                    </div>
                                    <button type="button" class="follow-button" on:click|stopPropagation={() => followUser(profile.user_id)}>
                                        {profile.is_follow ? "Following" : "Follow"}
                                    </button>
                                </div>
                            {/each}
                        </div>
                    </div>
                {/if}

                {#if threads}
                    <div class="threads-container">
                        {#each threads as thread, i (i)}
                            <ThreadComponent {thread} {user} compact={true} />
                        {/each}
                    </div>

                    {#if loading && hasMore}
                        <div class="loading-container">
                            <ThreadSkeleton compact={true} />
                            <ThreadSkeleton compact={true} />
                        </div>
                    {/if}

                    {#if !hasMore && threads.length > 0}
                        <div class="end-message">
                            <p>You're all caught up!</p>
                        </div>
                    {/if}
                {:else if !loading}
                    <div class="no-results">
                        <p>No threads found for your search.</p>
                    </div>
                {/if}
            </div>
        {/if}

        {#if activeTab === "latest"}
            <div class="threads-container">
                {#if latestThreads && latestThreads.length > 0}
                    {#each latestThreads as thread, i (i)}
                        <ThreadComponent {thread} {user} compact={true} />
                    {/each}

                    {#if loading && hasMore}
                        <div class="loading-container">
                            <ThreadSkeleton compact={true} />
                            <ThreadSkeleton compact={true} />
                        </div>
                    {/if}

                    {#if !hasMore && latestThreads.length > 0}
                        <div class="end-message">
                            <p>You're all caught up!</p>
                        </div>
                    {/if}
                {:else if !loading}
                    <div class="no-results">
                        <p>No recent threads found for your search.</p>
                    </div>
                {/if}
            </div>
        {/if}

        {#if activeTab === "people"}
            <div class="people-settings">
                <div class="page-size-selector">
                    <span>Show:</span>
                    {#each pageSizeOptions as size, i (i)}
                        <button
                            class="page-size-option {pageSize === size ? "active" : ""}"
                            on:click={() => handlePageSizeChange(size)}
                        >
                            {size}
                        </button>
                    {/each}
                </div>
            </div>

            <div class="people-container">
                {#if peopleResults && peopleResults.length > 0}
                    {#each peopleResults as profile, i (i)}
                        <div class="people-card" on:click={() => navigate(`/profile/${profile.username}`)}>
                            <img class="profile-picture" src={profile.profile_picture_url || "/default-avatar.png"} alt={profile.username} />
                            <div class="profile-info">
                                <div class="profile-name">{profile.name}</div>
                                <div class="profile-username">@{profile.username}</div>
                                <div class="profile-bio">{profile.bio || ""}</div>
                            </div>                            <button type="button" class="follow-button" on:click|stopPropagation={() => followUser(profile.user_id)}>
                                {profile.is_followed ? "Following" : "Follow"}
                            </button>
                        </div>
                    {/each}                    <div class="pagination">
                        <button
                            type="button"
                            class="pagination-button"
                            on:click={() => changePage(page - 1)}
                            disabled={page === 1}
                        >
                            Previous
                        </button>
                        <span>Page {page} of {totalPages}</span>
                        <button
                            type="button"
                            class="pagination-button"
                            on:click={() => changePage(page + 1)}
                            disabled={page === totalPages}
                        >
                            Next
                        </button>
                    </div>

                    {#if loading && hasMore}
                        <div class="loading-container">
                            <ThreadSkeleton compact={true} />
                            <ThreadSkeleton compact={true} />
                        </div>
                    {/if}

                    {#if !hasMore && peopleResults.length > 0}
                        <div class="end-message">
                            <p>No more profiles to show.</p>
                        </div>
                    {/if}
                {:else if !loading}
                    <div class="no-results">
                        <p>No people found matching your search.</p>
                    </div>
                {/if}
            </div>
        {/if}

        {#if activeTab === "media"}
                {#if latestThreads}
                     <NormalThreadContainer threads={latestThreads} {user} mediaOnly={true} />
                    {#if loading && hasMore}
                        <div class="loading-container full-width">
                            <ThreadSkeleton compact={true} />
                        </div>
                    {/if}

                    {#if !hasMore && mediaThreads.length > 0}
                        <div class="end-message full-width">
                            <p>No more media to show.</p>
                        </div>
                    {/if}
                {:else if !loading}
                    <div class="no-results full-width">
                        <p>No media found matching your search.</p>
                    </div>
                {/if}
        {/if}

        {#if activeTab === "communities"}
            <div class="communities-settings">
                <div class="page-size-selector">
                    <span>Show:</span>
                    {#each pageSizeOptions as size, i (i)}
                        <button
                            type="button"
                            class="page-size-option {pageSize === size ? "active" : ""}"
                            on:click={() => handlePageSizeChange(size)}
                        >
                            {size}
                        </button>
                    {/each}
                </div>
            </div>

            <div class="communities-container">
                {#if communitiesResults && communitiesResults.length > 0}
                {#each communitiesResults as community, i (i)}
                        <div class="community-card" on:click={() => navigate(`/community/${community.community_id}`)} role="button" tabindex="0" on:keydown={()=>{}}>
                            <img class="community-logo" src={community.logo_url} alt={community.name} />
                            <div class="community-info">
                                <div class="community-name">{community.name}</div>
                                <div class="community-description">{community.description || ""}</div>
                            </div>
                            <button
                                type="button"
                                class="join-button"
                                on:click|stopPropagation={() => requestToJoinCommunity(community.community_id)}
                                disabled={community.requested_to_join || community.is_member || community.is_requested || community.is_joined}
                            >
                                {community.is_member || community.is_joined ? "Member" : (community.requested_to_join || community.is_requested ? "Requested" : "Request to Join")}
                            </button>
                        </div>
                    {/each}

                    <div class="pagination">
                        <button
                            type="button"
                            class="pagination-button"
                            on:click={() => changePage(page - 1)}
                            disabled={page === 1}
                        >
                            Previous
                        </button>
                        <span>Page {page} of {totalPages}</span>
                        <button
                            type="button"
                            class="pagination-button"
                            on:click={() => changePage(page + 1)}
                            disabled={page === totalPages}
                        >
                            Next
                        </button>
                    </div>

                    {#if loading && hasMore}
                        <div class="loading-container">
                            <ThreadSkeleton compact={true} />
                            <ThreadSkeleton compact={true} />
                        </div>
                    {/if}

                    {#if !hasMore && communitiesResults.length > 0}
                        <div class="end-message">
                            <p>No more communities to show.</p>
                        </div>
                    {/if}
                {:else if !loading}
                    <div class="no-results">
                        <p>No communities found matching your search.</p>
                    </div>
                {/if}
            </div>
        {/if}
    {/if}
</main>

<style>
    .home-container {
        width: 100%;
    }

    .search-container {
        display: flex;
        margin-bottom: 16px;
        padding: 10px;
        border-bottom: 1px solid var(--border-color);
    }

    .search-input {
        flex: 1;
        padding: 12px 16px;
        border-radius: 20px 0 0 20px;
        border: 1px solid var(--border-color);
        background-color: var(--bg-secondary);
        color: var(--text-primary);
        font-size: 16px;
    }

    .search-button {
        display: flex;
        align-items: center;
        justify-content: center;
        width: 50px;
        border-radius: 0 20px 20px 0;
        border: 1px solid var(--border-color);
        border-left: none;
        background-color: var(--primary-color);
        cursor: pointer;
        color: white;
        transition: background-color 0.2s;
    }

    .search-button:hover {
        background-color: var(--primary-hover-color, #0077ff);
    }

    .search-icon {
        width: 18px;
        height: 18px;
    }

    .tab-header {
        display: flex;
        border-bottom: 1px solid var(--border-color);
        position: sticky;
        top: 0;
        background-color: var(--bg-primary);
        z-index: 10;
        overflow-x: auto;
        scrollbar-width: none;
    }

    .tab-header::-webkit-scrollbar {
        display: none;
    }

    .tab {
        flex: 1;
        text-align: center;
        padding: 16px 0;
        font-weight: bold;
        cursor: pointer;
        transition: background-color 0.2s;
        position: relative;
        white-space: nowrap;
        min-width: 80px;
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

    .full-width {
        width: 100%;
        grid-column: 1 / -1;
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

    .no-results, .no-threads {
        text-align: center;
        padding: 40px 20px;
        color: var(--text-secondary);
    }

    /* Top Tab Styles */
    .top-tab-container {
        display: flex;
        flex-direction: column;
        width: 100%;
    }

    .section-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 16px;
        border-bottom: 1px solid var(--border-color);
    }

    .section-header h3 {
        margin: 0;
        font-size: 18px;
    }

    .view-all-button {
        background: none;
        border: none;
        color: var(--primary-color);
        font-weight: bold;
        cursor: pointer;
    }

    .profiles-section {
        margin-bottom: 20px;
        border-bottom: 1px solid var(--border-color);
    }

    .profiles-container {
        display: flex;
        flex-direction: column;
    }

    .profile-card, .people-card {
        display: flex;
        align-items: center;
        padding: 16px;
        border-bottom: 1px solid var(--border-color);
        cursor: pointer;
        transition: background-color 0.2s;
    }

    .profile-card:hover, .people-card:hover {
        background-color: var(--hover-color);
    }

    .profile-picture {
        width: 50px;
        height: 50px;
        border-radius: 50%;
        object-fit: cover;
        margin-right: 12px;
    }

    .profile-info {
        flex: 1;
    }

    .profile-name {
        font-weight: bold;
        margin-bottom: 4px;
    }

    .profile-username {
        color: var(--text-secondary);
        font-size: 14px;
        margin-bottom: 4px;
    }

    .profile-followers {
        color: var(--text-secondary);
        font-size: 14px;
    }

    .profile-bio {
        color: var(--text-secondary);
        font-size: 14px;
        margin-top: 8px;
        display: -webkit-box;
        -webkit-line-clamp: 2;
        -webkit-box-orient: vertical;
        overflow: hidden;
    }

    .follow-button, .join-button {
        background-color: var(--primary-color);
        color: white;
        border: none;
        border-radius: 20px;
        padding: 8px 16px;
        font-weight: bold;
        cursor: pointer;
        transition: background-color 0.2s;
    }

    .follow-button:hover, .join-button:hover {
        background-color: var(--primary-hover-color, #0077ff);
    }

    /* Media Tab Styles */
    .media-grid {
        display: grid;
        grid-template-columns: repeat(3, 1fr);
        gap: 4px;
        padding: 4px;
    }

    .media-item {
        aspect-ratio: 1 / 1;
        overflow: hidden;
        position: relative;
        cursor: pointer;
    }

    .media-item img, .media-item video {
        width: 100%;
        height: 100%;
        object-fit: cover;
    }

    .play-indicator {
        position: absolute;
        top: 50%;
        left: 50%;
        transform: translate(-50%, -50%);
        background-color: rgba(0, 0, 0, 0.5);
        color: white;
        border-radius: 50%;
        width: 40px;
        height: 40px;
        display: flex;
        align-items: center;
        justify-content: center;
    }

    .play-indicator svg {
        width: 20px;
        height: 20px;
    }

    .gif-indicator {
        position: absolute;
        top: 8px;
        left: 8px;
        background-color: rgba(0, 0, 0, 0.7);
        color: white;
        border-radius: 4px;
        font-size: 12px;
        padding: 2px 6px;
        font-weight: bold;
    }

    /* Community Tab Styles */
    .communities-container {
        display: flex;
        flex-direction: column;
    }

    .community-card {
        display: flex;
        align-items: center;
        padding: 16px;
        border-bottom: 1px solid var(--border-color);
        cursor: pointer;
        transition: background-color 0.2s;
    }

    .community-card:hover {
        background-color: var(--hover-color);
    }

    .community-logo {
        width: 50px;
        height: 50px;
        border-radius: 10px;
        object-fit: cover;
        margin-right: 12px;
    }

    .community-info {
        flex: 1;
    }

    .community-name {
        font-weight: bold;
        margin-bottom: 4px;
    }

    .community-description {
        color: var(--text-secondary);
        font-size: 14px;
        display: -webkit-box;
        -webkit-line-clamp: 2;
        -webkit-box-orient: vertical;
        overflow: hidden;
    }

    /* Page Size Selector */
    .people-settings, .communities-settings {
        padding: 12px 16px;
        border-bottom: 1px solid var(--border-color);
    }

    .page-size-selector {
        display: flex;
        align-items: center;
        gap: 8px;
    }

    .page-size-selector span {
        color: var(--text-secondary);
        font-size: 14px;
    }

    .page-size-option {
        background: none;
        border: 1px solid var(--border-color);
        border-radius: 4px;
        padding: 4px 8px;
        cursor: pointer;
        color: var(--text-primary);
    }

    .page-size-option.active {
        background-color: var(--primary-color);
        color: white;
        border-color: var(--primary-color);
    }

    .pagination {
        display: flex;
        justify-content: center;
        align-items: center;
        gap: 16px;
        margin: 16px 0;
    }

    .pagination-button {
        background-color: var(--primary-color);
        color: white;
        border: none;
        border-radius: 4px;
        padding: 8px 16px;
        cursor: pointer;
        transition: background-color 0.2s;
    }

    .pagination-button:disabled {
        background-color: var(--disabled-color);
        cursor: not-allowed;
    }

    @keyframes fadeIn {
        from { opacity: 0; }
        to { opacity: 1; }
    }

    @media (max-width: 768px) {
        .media-grid {
            grid-template-columns: repeat(2, 1fr);
        }
    }

    @media (max-width: 480px) {
        .tab {
            padding: 12px 8px;
            font-size: 14px;
        }

        .media-grid {
            grid-template-columns: repeat(1, 1fr);
        }
    }
</style>
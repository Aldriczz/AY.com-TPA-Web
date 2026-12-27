<script lang="ts">
  import { onMount } from "svelte";
  import type { Community, User, Thread } from "../../lib/interface/interfaces";
  import { community as communityAPI } from "../../lib/api/community";
  import { thread as threadAPI } from "../../lib/api/thread";
  import { link } from "svelte-routing";
  import Avatar from "../Avatar.svelte";
  import StateMessage from "../StateMessage.svelte";
  import VerifiedBadge from "../VerifiedBadge.svelte";
  import ThreadSkeleton from "../thread/ThreadSkeleton.svelte";
  import CommunityMembersModal from "../community/CommunityMembersModal.svelte";
  import TopCommunityMembers from "../community/TopCommunityMembers.svelte";
  import JoinRequestsManager from "../community/JoinRequestsManager.svelte";
  import NormalThreadContainer from "../thread/NormalThreadContainer.svelte";
  import { formatExactTimestamp } from "../../utils/helper";

  export let user: User;
  export let communityId: string;

  let communityData: Community | null = null;
  let moderators : User[] = [];
  let threads: Thread[] = [];
  let loading = true;
  let detailsFailed = false;
  let threadsFailed = false;
  let activeTab: "top" | "latest" | "media" | "about" | "manage" = "top";
  let showMembersModal = false;
  let memberCount : number;

  $: isModerator = communityData?.is_moderator || communityData?.is_owner || false;
  $: isOwner = communityData?.is_owner || false;

  async function fetchCommunityDetails() {
    try {
      const response = await communityAPI.getCommunityById(communityId);
      detailsFailed = !response.success;

      if (response.success) {
        communityData = response.data.community;
      }
      const memberResponse = await communityAPI.getCommunityMemberCount(communityId);
      if (memberResponse.success) {
        memberCount = memberResponse.data.count;
      }
    } catch (error) {
      detailsFailed = !communityData;
      console.error("Error fetching community details:", error);
    }
  }

  async function fetchThreads() {
    try {
      loading = true;

      let orderBy = "likes";
      if (activeTab === "latest") {
        orderBy = "created_at";
      }

      const response = await threadAPI.getThreadsByCommunityId(communityId, orderBy);
      threadsFailed = !response.success;
      if (response.success) {
        const newThreads = response.data.threads || [];
        if (activeTab === "media") {
          threads = newThreads.filter((t : Thread) =>
            (t.media && t.media.length > 0)
          );
        } else {
          threads = newThreads;
        }

      }
    } catch (error) {
      threadsFailed = true;
      console.error("Error fetching community threads:", error);
    } finally {
      loading = false;
    }
  }

  async function fetchModerators() {
    try {
      loading = true;
      const response = await communityAPI.getCommunityMembersByRole(communityId, "moderator");
      if (response.success) {
        moderators = response.data.members;
      } else {
        console.error("Failed to fetch moderators:", response.message);
      }
    } catch (error) {
      console.error("Error fetching moderators:", error);
    } finally {
      loading = false;
    }
  }

  function switchTab(tab: "top" | "latest" | "media" | "about" | "manage") {
    if (activeTab !== tab) {
      activeTab = tab;
      threads = [];
      loading = false;

      if (tab !== "about" && tab !== "manage") {
        fetchThreads();
      }

      if(tab === "about") {
        fetchModerators();
      }
    }
  }

  async function handleJoinCommunity() {
    if (!communityData) return;

    try {
      const response = await communityAPI.createJoinRequest(communityId);
      if (response.success) {
        if (communityData) {
          communityData.is_requested = true;
        }
      }
    } catch (error) {
      console.error("Error joining community:", error);
    }
  }

  function handleLeaveCommunity() {
    if (!communityData) return;

    communityAPI.leaveCommunity(communityId)
      .then(response => {
        if (response.success) {
          if (communityData) {
            communityData.is_joined = false;
            communityData.member_count = (communityData.member_count || 0) - 1;
          }
        }
      })
      .catch(error => {
        console.error("Error leaving community:", error);
      });
      window.location.reload();
  }

  function openMembersModal() {
    showMembersModal = true;
  }

  function closeMembersModal() {
    showMembersModal = false;
  }

  onMount(() => {
    fetchCommunityDetails();
    fetchThreads();
  });
</script>

<main>
  {#if communityData}
    <header class="cover sheet">
      <div class="cover-art">{#if communityData.banner_url}<img src={communityData.banner_url} alt="" width="1200" height="400" />{/if}</div>
      <Avatar src={communityData.logo_url} name={communityData.name} size={64} />
      <h1>{communityData.name}</h1>
      <div class="cover-line">
        {#if communityData.Category}<span class="tag">{communityData.Category.category_name}</span>{/if}
        <button type="button" class="count" on:click={openMembersModal}>{memberCount || 0} {memberCount === 1 ? "member" : "members"}</button>
      </div>
      {#if communityData.is_joined}
        <button type="button" class="btn small" on:click={handleLeaveCommunity}>Leave community</button>
      {:else if communityData.is_requested}
        <span class="status wait">Request sent</span>
      {:else}
        <button type="button" class="btn primary" on:click={handleJoinCommunity}>Ask to join</button>
      {/if}
    </header>
  {:else if detailsFailed}
    <div class="missing">
      <StateMessage error title="This community could not be loaded" text="It may have been removed, or the server did not answer." action="Try again" on:action={() => { fetchCommunityDetails(); fetchThreads(); }} />
    </div>
  {:else}
    <p class="sr-only" role="status">Loading the community...</p>
    <div class="cover sheet"><div class="skeleton-box wait"></div></div>
  {/if}

  {#if !detailsFailed}
    <div class="tabs">
      <button type="button" class="tab" class:active={activeTab === "top"} aria-pressed={activeTab === "top"} on:click={() => switchTab("top")}>Top</button>
      <button type="button" class="tab" class:active={activeTab === "latest"} aria-pressed={activeTab === "latest"} on:click={() => switchTab("latest")}>Latest</button>
      <button type="button" class="tab" class:active={activeTab === "media"} aria-pressed={activeTab === "media"} on:click={() => switchTab("media")}>Media</button>
      <button type="button" class="tab" class:active={activeTab === "about"} aria-pressed={activeTab === "about"} on:click={() => switchTab("about")}>About</button>
      {#if isModerator || communityData?.is_owner}
        <button type="button" class="tab" class:active={activeTab === "manage"} aria-pressed={activeTab === "manage"} on:click={() => switchTab("manage")}>Manage</button>
      {/if}
    </div>

    {#if activeTab === "about"}
      {#if communityData}
        <div class="about">
          <section>
            <h2>What it is for</h2>
            <p>{communityData.description || "No description yet."}</p>
            <p class="hint">Founded {formatExactTimestamp(communityData.created_at)}</p>
          </section>
          <section>
            <h2>Rules</h2>
            <p class="rules">{communityData.rule_description || "No rules written yet."}</p>
          </section>
          <section>
            <h2>Moderators</h2>
            {#if moderators?.length}
              <ul class="rows">
                {#each moderators as moderator, index (index)}
                  <li>
                    <a class="person" href="/profile/{moderator.user_id}" use:link>
                      <Avatar src={moderator.profile_picture_url} name={moderator.name} />
                      <span class="person-text">
                        <span class="person-name">{moderator.name}{#if moderator.is_verified}<VerifiedBadge size="small" />{/if}</span>
                        <span class="person-sub">@{moderator.username}</span>
                      </span>
                    </a>
                  </li>
                {/each}
              </ul>
            {:else}
              <p class="hint">{loading ? "Loading moderators..." : "There are no moderators besides the founder."}</p>
            {/if}
          </section>
        </div>
      {/if}
    {:else if activeTab === "manage" && isModerator}
      <JoinRequestsManager {communityId} />
    {:else}
      {#if activeTab === "top"}
        <div class="top-people"><TopCommunityMembers {communityId} /></div>
      {/if}
      {#if loading && threads.length === 0}
        <p class="sr-only" role="status">Loading posts...</p>
        <div class="stack">
          <ThreadSkeleton />
          <ThreadSkeleton compact />
        </div>
      {:else if threadsFailed}
        <StateMessage error title="Posts could not be loaded" text="The server did not answer as expected." action="Try again" on:action={fetchThreads} />
      {:else}
        <NormalThreadContainer {threads} {user} {loading} isUserCanEdit={false} mediaOnly={activeTab === "media"} />
      {/if}
    {/if}
  {/if}
</main>

{#if communityData && showMembersModal}
  <CommunityMembersModal
    visible={showMembersModal}
    onClose={closeMembersModal}
    {communityId}
    {isOwner}
    {isModerator}
    currentUserId={user.user_id}
  />
{/if}

<style>
  .tabs {
    margin: var(--s3) 0 var(--s4);
  }

  .count {
    min-height: var(--tap);
    color: inherit;
    font-weight: 600;
    text-decoration: underline;
    text-underline-offset: 0.18em;
  }

  .count:hover {
    color: var(--text-primary);
  }

  .count:active {
    color: var(--accent-color);
  }

  .missing {
    margin-top: var(--s5);
  }

  .wait {
    width: 220px;
    height: 28px;
  }

  .top-people {
    padding: var(--s2) 0 var(--s5);
  }

  .about {
    display: grid;
    gap: var(--s6);
    padding: var(--s2) 0 var(--s6);
  }

  .about section {
    display: grid;
    grid-template-columns: 160px minmax(0, 1fr);
    gap: var(--s2) var(--s5);
  }

  .about h2 {
    grid-row: span 3;
    font-size: var(--t-md);
  }

  .about .rows {
    margin-top: calc(-1 * var(--s3));
  }

  .rules {
    white-space: pre-line;
  }

  @media (max-width: 700px) {
    .about section {
      grid-template-columns: minmax(0, 1fr);
    }

    .about h2 {
      grid-row: auto;
    }
  }
</style>

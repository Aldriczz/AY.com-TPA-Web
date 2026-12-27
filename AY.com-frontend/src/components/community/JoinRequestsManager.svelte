<script lang="ts">
  import { onMount } from "svelte";
  import type { JoinRequest, User } from "../../lib/interface/interfaces";
  import { community as communityAPI } from "../../lib/api/community";
  import { formatExactTimestamp } from "../../utils/helper";
  import { link } from "svelte-routing";
  import Avatar from "../Avatar.svelte";
  import Icon from "../Icon.svelte";
  import VerifiedBadge from "../VerifiedBadge.svelte";

  export let communityId: string;

  let joinRequests: JoinRequest[] = [];
  let loading = true;
  let searchTerm = "";
  let filteredRequests: JoinRequest[] = [];

  $: if (joinRequests) {filteredRequests = joinRequests.filter(request =>
    request.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
    request.username.toLowerCase().includes(searchTerm.toLowerCase())
  );}

  async function fetchJoinRequests() {
    try {
      loading = true;
      const response = await communityAPI.getCommunityJoinRequests(communityId);
      if (response.success) {
        joinRequests = response.data.requests;
      }
    } catch (error) {
      console.error("Failed to fetch join requests:", error);
    } finally {
      loading = false;
    }
  }

  async function approveRequest(requestId: string) {
    try {
      const response = await communityAPI.approveJoinRequestToCommunity(requestId);
      if (response.success) {
        joinRequests = joinRequests.filter(request => request.request_id !== requestId);
      }
    } catch (error) {
      console.error("Failed to approve join request:", error);
    }
  }

  async function rejectRequest(requestId: string) {
    try {
      const response = await communityAPI.rejectJoinRequestToCommunity(requestId);
      if (response.success) {
        joinRequests = joinRequests.filter(request => request.request_id !== requestId);
      }
    } catch (error) {
      console.error("Failed to reject join request:", error);
    }
  }

  onMount(() => {
    fetchJoinRequests();
  });
</script>

<div class="sheet requests">
  <div class="head">
    <h2>Requests to join</h2>
    <label class="search">
      <Icon name="search" size={18} />
      <span class="sr-only">Search requests</span>
      <input type="text" class="input" placeholder="Search requests" bind:value={searchTerm} />
    </label>
  </div>

  {#if loading}
    <p class="end" role="status">Loading requests...</p>
  {:else if filteredRequests.length > 0}
    <ul class="rows">
      {#each filteredRequests as request, index (index)}
        <li>
          <a class="person" href="/profile/{request.user_id}" use:link>
            <Avatar src={request.profile_picture_url} name={request.name} />
            <span class="person-text">
              <span class="person-name">{request.name}{#if request.is_verified}<VerifiedBadge size="small" />{/if}</span>
              <span class="person-sub">@{request.username}, asked {formatExactTimestamp(request.created_at)}</span>
            </span>
          </a>
          <div class="actions">
            <button type="button" class="btn small" on:click={() => rejectRequest(request.request_id)}>Decline</button>
            <button type="button" class="btn primary small" on:click={() => approveRequest(request.request_id)}>Let in</button>
          </div>
        </li>
      {/each}
    </ul>
  {:else}
    <p class="end">{searchTerm ? `No request matches "${searchTerm}".` : "Nobody is waiting to join."}</p>
  {/if}
</div>

<style>
  .requests {
    padding: var(--s4) 20px;
  }

  .head {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--s3);
  }

  h2 {
    flex: 1 1 180px;
    font-size: var(--t-md);
  }

  .search {
    flex: 1 1 200px;
  }
</style>

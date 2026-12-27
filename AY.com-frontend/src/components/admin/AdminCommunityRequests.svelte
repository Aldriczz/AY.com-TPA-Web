<script lang="ts">
  import { onMount } from "svelte";
  import type { Community } from "../../lib/interface/interfaces";
  import Alert from "../Alert.svelte";
  import StateMessage from "../StateMessage.svelte";
  import { community } from "../../lib/api/community";
  import { userAPI } from "../../lib/api/user";
  import { formatExactTimestamp } from "../../utils/helper";

  let requests: Community[] = [];
  let creators: Record<string, string> = {};
  let isLoading = true;
  let error = "";
  let success = "";

  onMount(async () => {
    await loadRequests();
  });

  async function loadRequests() {
    try {
      isLoading = true;
      error = "";
      const response = await community.getAllPendingCommunities();

      if(response.success){
        requests = response.data.communities;
        await loadCreators();
      } else {
        error = "Failed to load community requests: " + response.message;
      }

    } catch (err) {
      error = "An error occurred while loading community requests" + err;
    } finally {
      isLoading = false;
    }
  }

  async function loadCreators() {
    const ids = [...new Set((requests ?? []).map(r => r.creator_id))];
    const names = await Promise.all(ids.map(async id => {
      try {
        const { name, username } = (await userAPI.getUserById(id)).data;
        return [id, `${name} (@${username})`];
      } catch (err) {
        console.error("Failed to load community creator:", err);
        return [id, "Unknown user"];
      }
    }));
    creators = Object.fromEntries(names);
  }

  async function handleApprove(request: Community) {
    try {
      if (!confirm(`Are you sure you want to approve community: ${request.name}?`)) {
        return;
      }

      error = "";
      success = "";

      const response = await community.approveRequestToCreateCommunity(request.community_id);
      if(response.success){
          requests = requests.filter(r => r.community_id !== request.community_id);
          success = `Community "${request.name}" has been approved.`;
      }
    } catch (err) {
      error = "An error occurred while approving the community request" + err;
    }
  }

  async function handleReject(request: Community) {
    try {
      if (!confirm(`Are you sure you want to reject community: ${request.name}?`)) {
        return;
      }

      error = "";
      success = "";

      const response = await community.rejectRequestToCreateCommunity(request.community_id);
      if(response.success){
          requests = requests.filter(r => r.community_id !== request.community_id);
          success = `Community "${request.name}" has been rejected.`;
      }
    } catch (err) {
      error = "An error occurred while rejecting the community request" + err;
    }
  }
</script>

<h2>Community requests</h2>
{#if error && requests?.length}
  <Alert type="error" message={error} />
{/if}
{#if success}
  <Alert type="success" message={success} />
{/if}

{#if isLoading}
  <p class="end" role="status">Loading requests...</p>
{:else if error && !requests?.length}
  <StateMessage error title="Requests could not be loaded" text={error} action="Try again" on:action={loadRequests} />
{:else if !requests?.length}
  <StateMessage title="No request is waiting" text="When somebody starts a community, you decide here." />
{:else}
  <ul class="sheet rows">
    {#each requests as request (request.community_id)}
      <li class="request-card">
        <div class="what">
          <h3>{request.name}</h3>
          <p>{request.description}</p>
          <p class="hint">From {creators[request.creator_id]}, {request.Category?.category_name || "no category"}, {formatExactTimestamp(request.created_at)}</p>
        </div>
        {#if request.status === "pending"}
          <div class="actions">
            <button type="button" class="btn small" on:click={() => handleReject(request)}>Reject</button>
            <button type="button" class="btn primary small" on:click={() => handleApprove(request)}>Approve</button>
          </div>
        {:else}
          <span class="status {request.status === "approved" ? "good" : "bad"}">{request.status}</span>
        {/if}
      </li>
    {/each}
  </ul>
{/if}

<style>
  h2 {
    margin-bottom: var(--s3);
    font-size: var(--t-lg);
  }

  .rows {
    padding: var(--s1) 20px;
  }

  .what {
    display: grid;
    flex: 1 1 320px;
    gap: var(--s1);
  }

  h3 {
    font-size: var(--t-md);
  }
</style>

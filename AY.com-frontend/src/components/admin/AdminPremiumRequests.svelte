<script lang="ts">
  import { onMount } from "svelte";
  import type { PremiumRequest } from "../../lib/interface/interfaces";
  import Alert from "../Alert.svelte";
  import Avatar from "../Avatar.svelte";
  import StateMessage from "../StateMessage.svelte";
  import { userAPI } from "../../lib/api/user";
  let requests: PremiumRequest[] = [];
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

      const response = await userAPI.getPremiumRequests();
      if (response.success) {
        requests = response.data;
      } else {
        error = response.message;
      }

    } catch (err) {
      error = "An error occurred while loading premium requests" + err;
    } finally {
      isLoading = false;
    }
  }

  async function handleApprove(request: PremiumRequest) {
    try {
      if (!confirm(`Are you sure you want to approve premium request for: ${request.user_details.username}?`)) {
        return;
      }

      error = "";
      success = "";
      const response = await userAPI.acceptPremiumRequest(request.request_id);
      if(response.success) {
        requests = requests.filter(r => r.request_id !== request.request_id);
        success = response.message;
      } else {
        error = response.message;
      }
    } catch (err) {
      error = "An error occurred while approving the premium request" + err;
    }
  }

  async function handleReject(request: PremiumRequest) {
    try {
      if (!confirm(`Are you sure you want to reject premium request for: ${request.user_details.name}?`)) {
        return;
      }

      error = "";
      success = "";
      const response = await userAPI.rejectPremiumRequest(request.request_id);
      if(response.success) {
        requests = requests.filter(r => r.request_id !== request.request_id);
        success = response.message;
      } else {
        error = response.message;
      }
    } catch (err) {
      error = "An error occurred while rejecting the premium request"  + err;
    }
  }


</script>

<h2>Premium requests</h2>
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
  <StateMessage title="No request is waiting" text="When somebody applies for Premium, you decide here." />
{:else}
  <ul class="sheet rows">
    {#each requests as request (request.request_id)}
      <li class="request-card">
        <span class="person">
          <Avatar src={request.user_details.profile_picture_url} name={request.user_details.name} />
          <span class="person-text">
            <span class="person-name">{request.user_details.name}</span>
            <span class="person-sub">@{request.user_details.username}</span>
          </span>
        </span>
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
</style>

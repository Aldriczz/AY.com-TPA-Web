<script lang="ts">
  import { link } from "svelte-routing";
  import Avatar from "../Avatar.svelte";
  import type { Community } from "../../lib/interface/community";
  import { community } from "../../lib/api/community";

  export let communityData: Community;
  export let compact: boolean = false;

  let isProcessing = false;
  let errorMessage = "";
  let successMessage = "";


  async function handleJoinRequest(e: MouseEvent) {
    e.stopPropagation();

    if (isProcessing || communityData.is_joined || communityData.is_requested) {
      return;
    }

    isProcessing = true;
    errorMessage = "";
    successMessage = "";

    try {
      const response = await community.createJoinRequest(communityData.community_id);

      if (response.success) {
        successMessage = "Request to join sent successfully";
        communityData.is_requested = true;
      } else {
        errorMessage = response.message || "Failed to send join request";
      }
    } catch (error) {
      errorMessage = error instanceof Error ? error.message : "An error occurred";
    } finally {
      isProcessing = false;

      if (successMessage || errorMessage) {
        setTimeout(() => {
          successMessage = "";
          errorMessage = "";
        }, 3000);
      }
    }
  }
</script>

<li class="community" class:compact>
  <div class="top">
    <a class="person" href="/communities/{communityData.community_id}" use:link>
      <Avatar src={communityData.logo_url} name={communityData.name} size={compact ? 44 : 56} />
      <span class="person-text">
        <span class="name">{communityData.name}</span>
        <span class="person-sub">
          {communityData.Category ? communityData.Category.category_name : "General"}{#if communityData.member_count !== undefined}, {communityData.member_count} {communityData.member_count === 1 ? "member" : "members"}{/if}
        </span>
      </span>
    </a>

    {#if !compact}
      {#if communityData.is_joined}
        <span class="status good">Member</span>
      {:else if communityData.is_requested}
        <span class="status wait">Request sent</span>
      {:else}
        <button type="button" class="btn small" on:click={handleJoinRequest} disabled={isProcessing}>
          {isProcessing ? "Sending..." : "Ask to join"}
        </button>
      {/if}
    {/if}
  </div>

  {#if !compact}
    <p>{communityData.description || "No description yet."}</p>
  {/if}

  {#if successMessage}
    <p class="done" role="status">{successMessage}</p>
  {/if}
  {#if errorMessage}
    <p class="field-error" role="alert">{errorMessage}</p>
  {/if}
</li>

<style>
  .community {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--s3);
    padding: 18px 20px;
  }

  .top {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--s3);
  }

  .person {
    flex: 1 1 200px;
  }

  .person:hover .name {
    text-decoration: underline;
  }

  .name {
    display: block;
    font-family: var(--font-head);
    font-weight: 700;
    font-size: var(--t-md);
    line-height: 1.25;
  }

  .compact .name {
    font-size: var(--t-base);
  }

  p {
    color: var(--text-secondary);
    font-size: 0.9375rem;
  }

  .done {
    color: var(--success-color);
  }

  @media (max-width: 700px) {
    .community {
      padding: var(--s4);
    }
  }
</style>

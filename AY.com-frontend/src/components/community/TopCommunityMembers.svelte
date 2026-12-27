<script lang="ts">
  import { onMount } from "svelte";
  import type { User } from "../../lib/interface/interfaces";
  import { community as communityAPI } from "../../lib/api/community";
  import { link } from "svelte-routing";
  import Avatar from "../Avatar.svelte";
  import VerifiedBadge from "../VerifiedBadge.svelte";

  export let communityId: string;

  let members: User[] = [];
  let loading = true;

  async function fetchTopMembers() {
    try {
      loading = true;
      const response = await communityAPI.getTopThreeMembers(communityId);
      if (response.success) {
        members = response.data.members.slice(0, 3);
      }
    } catch (error) {
      console.error("Failed to fetch top community members:", error);
    } finally {
      loading = false;
    }
  }


  onMount(() => {
    fetchTopMembers();
  });
</script>

<section>
  <h2>Most followed members</h2>
  {#if loading}
    <p class="hint" role="status">Loading members...</p>
  {:else if members.length > 0}
    <ol>
      {#each members as member, index (index)}
        <li>
          <a class="person" href="/profile/{member.user_id}" use:link>
            <Avatar src={member.profile_picture_url} name={member.name} />
            <span class="person-text">
              <span class="person-name">{member.name}{#if member.is_verified}<VerifiedBadge size="small" />{/if}</span>
              <span class="person-sub">{member.follower_count || 0} {member.follower_count === 1 ? "follower" : "followers"}</span>
            </span>
          </a>
        </li>
      {/each}
    </ol>
  {:else}
    <p class="hint">There are no members to show yet.</p>
  {/if}
</section>

<style>
  h2 {
    margin-bottom: var(--s3);
    font-size: var(--t-md);
  }

  ol {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 180px), 1fr));
    gap: var(--s3) var(--s4);
  }
</style>

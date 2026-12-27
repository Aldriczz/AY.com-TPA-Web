<script lang="ts">
  import { link } from "svelte-routing";
  import Avatar from "../Avatar.svelte";
  import Icon from "../Icon.svelte";
  import VerifiedBadge from "../VerifiedBadge.svelte";
  import type { User } from "../../lib/interface/interfaces";

  export let user: User;
  export let profileUser: User;
  export let showBio: boolean = true;
  export let onFollowClick: (userId: string) => void;


  function handleFollowClick(event: Event) {
    event.stopPropagation();
    onFollowClick(profileUser.user_id);
  }
</script>

<li>
  <a class="person" href="/profile/{profileUser.user_id}" use:link>
    <Avatar src={profileUser.profile_picture_url} name={profileUser.name} size={48} />
    <span class="person-text">
      <span class="person-name">{profileUser.name}{#if profileUser.is_verified}<VerifiedBadge size="small" />{/if}</span>
      <span class="person-sub">@{profileUser.username}</span>
    </span>
  </a>
  {#if profileUser.user_id !== user.user_id}
    <button type="button" class="btn small" aria-pressed={!!profileUser.is_follow} aria-label="{profileUser.is_follow ? "Following" : "Follow"} {profileUser.name}" on:click={handleFollowClick}>
      {#if profileUser.is_follow}<Icon name="check" size={16} />{/if}
      {profileUser.is_follow ? "Following" : "Follow"}
    </button>
  {/if}
  {#if showBio && profileUser.bio}
    <p>{profileUser.bio.slice(0, 100)}{profileUser.bio.length > 100 ? "..." : ""}</p>
  {/if}
</li>

<style>
  p {
    flex-basis: 100%;
    padding-left: 60px;
    color: var(--text-secondary);
    font-size: 0.9375rem;
  }

  @media (max-width: 700px) {
    p {
      padding-left: 0;
    }
  }
</style>

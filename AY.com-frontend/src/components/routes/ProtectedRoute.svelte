<script lang="ts">
  import { onMount } from "svelte";
  import { auth } from "../../lib/api/auth";
  import type { User } from "../../lib/interface/interfaces";

  export let component;
  export let params = {};
  let user: User | null;

  let isAllowed = false;

  onMount(async () => {
    const valid = await auth.protectRoute();
    if (valid) {
      isAllowed = true;
      const response = await auth.getCurrentUser();
        if (response.success) {
            user = response.data as User;
        }else{
          user = null;
          auth.logout();
        }
    } else {
      user = null;
      auth.logout();
    }
  });
</script>

{#if isAllowed}
  <svelte:component this={component} {user} {...params} />
{/if}
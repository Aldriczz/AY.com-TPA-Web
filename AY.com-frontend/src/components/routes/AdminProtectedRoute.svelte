<script lang="ts">
  import { onMount } from "svelte";
  import { auth } from "../../lib/api/auth";
  import { navigate } from "svelte-routing";
  import type { User } from "../../lib/interface/interfaces";
  import PageLoading from "../PageLoading.svelte";

  export let component;
  export let params = {};
  let user: User | null;

  let isAllowed = false;
  let isLoading = true;

  onMount(async () => {
    const valid = await auth.protectRoute();
    if (valid) {
      const response = await auth.getCurrentUser();
      if (response.success) {
        user = response.data as User;

        if (user && user.is_admin) {
          isAllowed = true;
        } else {
          navigate("/");
        }
      } else {
        user = null;
        auth.logout();
      }
    } else {
      user = null;
      auth.logout();
    }
    isLoading = false;
  });
</script>

{#if isLoading}
  <PageLoading />
{:else if isAllowed && user}
  <svelte:component this={component} {user} {...params} />
{/if}

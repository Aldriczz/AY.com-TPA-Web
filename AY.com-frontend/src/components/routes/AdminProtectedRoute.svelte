<script lang="ts">
  import { onMount } from "svelte";
  import { auth } from "../../lib/api/auth";
  import { navigate } from "svelte-routing";
  import type { User } from "../../lib/interface/interfaces";

  export let component;
  export let params = {};
  let user: User | null;

  let isAllowed = false;
  let isLoading = true;

  onMount(async () => {
    const valid = await auth.protectRoute();
    if (valid) {
      const response = await auth.getCurrentUser();
      console.log("Current user response:", response);
      if (response.success) {
        user = response.data as User;

        if (user && user.is_admin) {
          isAllowed = true;
        } else {
          console.log("Access denied: User is not an admin");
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
  <div class="loading-container">
    <div class="loading-spinner"></div>
    <p>Loading...</p>
  </div>
{:else if isAllowed && user}
  <svelte:component this={component} {user} {...params} />
{/if}

<style>
  .loading-container {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    height: 100vh;
  }

  .loading-spinner {
    width: 40px;
    height: 40px;
    border: 4px solid rgba(0, 0, 0, 0.1);
    border-left-color: var(--accent-color, #1DA1F2);
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin-bottom: 16px;
  }

  @keyframes spin {
    to { transform: rotate(360deg); }
  }
</style>
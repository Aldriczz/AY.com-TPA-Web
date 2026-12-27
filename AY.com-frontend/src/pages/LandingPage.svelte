<script lang="ts">
  import { onMount } from "svelte";
  import Button from "../components/Button.svelte";
  import AuthShell from "../components/layouts/AuthShell.svelte";
  import { auth } from "../lib/api/auth";
  import { navigate } from "svelte-routing";

  let isLoggedIn = false;

  onMount(async () => {
    isLoggedIn = await auth.isAuthenticated();
    if (isLoggedIn) {
      navigate("/");
    }
  });

  function goToLogin() {
    navigate("/login");
  }
</script>

<AuthShell title="Write to the people and communities that you care about" text="Post text and pictures, join a community, or send a message to one person or a group.">
  <div class="choices">
    <Button on:click={() => navigate("/register")} variant="primary">Create an account</Button>
    <Button on:click={goToLogin} variant="secondary">Sign in</Button>
  </div>
</AuthShell>

<style>
  .choices {
    display: flex;
    flex-wrap: wrap;
    gap: var(--s3);
  }
</style>

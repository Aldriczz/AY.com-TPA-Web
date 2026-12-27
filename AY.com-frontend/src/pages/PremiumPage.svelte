<script lang="ts">
    import type { User } from "../lib/interface/interfaces";
    import PageLoading from "../components/PageLoading.svelte";
    import SideLayout from "../components/layouts/SideLayout.svelte";
    import CenterPremiumPage from "../components/layouts/CenterPremiumPage.svelte";

    export let user: User | null = null;
    let isLoading = true;
    $: isLoading = user ? false : true;

</script>

{#if isLoading}
    <PageLoading />
{:else if user}
    <SideLayout {user} currentPath="/premium">
      <CenterPremiumPage {user} />
    </SideLayout>
{:else}
    <p>User not found.</p>
{/if}
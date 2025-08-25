<script lang="ts">
    import type { User } from "../lib/interface/interfaces";
    import SideLayout from "../components/layouts/SideLayout.svelte";
    import CenterPremiumPage from "../components/layouts/CenterPremiumPage.svelte";

    export let user: User | null = null;
    export let id: string | null = null;
    let isLoading = true;
    $: isLoading = user ? false : true;

</script>

{#if isLoading}
    <p>Loading...</p>
{:else if user}
    <SideLayout component={CenterPremiumPage} {user} {id} />
{:else}
    <p>User not found.</p>
{/if}
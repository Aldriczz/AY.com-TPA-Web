<script lang="ts">
    import type { User } from "../lib/interface/interfaces";
    import SideLayout from "../components/layouts/SideLayout.svelte";
    import CenterOtherProfilePage from "../components/layouts/CenterOtherProfilePage.svelte";

    export let user: User | null = null;
    export let id: string | null = null;
    let isLoading = true;
    $: isLoading = user ? false : true;

</script>

{#if isLoading}
    <p>Loading...</p>
{:else if user}
    <SideLayout component={CenterOtherProfilePage} {user} {id} currentPath="/profile" />
{:else}
    <p>User not found.</p>
{/if}
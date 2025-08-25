<script lang="ts">
    import type { User } from "../lib/interface/interfaces";
    import SideLayout from "../components/layouts/SideLayout.svelte";
    import MessagesPageLayout from "../components/layouts/MessagesPageLayout.svelte";

    export let user: User | null = null;
    let isLoading = true;
    $: isLoading = user ? false : true;

</script>

{#if isLoading}
    <p>Loading...</p>
{:else if user}
    <SideLayout component={MessagesPageLayout} {user} rightSideActive={false} currentPath="/messages" />
{:else}
    <p>User not found.</p>
{/if}
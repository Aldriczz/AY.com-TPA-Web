<script lang="ts">
    import type { User } from "../lib/interface/interfaces";
    import SideLayout from "../components/layouts/SideLayout.svelte";
    import CenterCommunityDetailPage from "../components/layouts/CenterCommunityDetailPage.svelte";

    export let user: User | null = null;
    export let id: string;
    let isLoading = true;
    $: isLoading = user ? false : true;

    const currentPath = `/communities/${id}`;
</script>

{#if isLoading}
    <p>Loading...</p>
{:else if user}
    <SideLayout component={CenterCommunityDetailPage} {user} communityId={id} {currentPath} />
{:else}
    <p>User not found.</p>
{/if}
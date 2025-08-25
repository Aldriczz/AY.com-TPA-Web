<script lang="ts">
    import type { User } from "../lib/interface/interfaces";
    import SideLayout from "../components/layouts/SideLayout.svelte";
    import CenterBookmarksPage from "../components/layouts/CenterBookmarksPage.svelte";

    export let user: User | null = null;
    let isLoading = true;
    $: isLoading = user ? false : true;

</script>

{#if isLoading}
    <p>Loading...</p>
{:else if user}
    <SideLayout component={CenterBookmarksPage} {user} currentPath="/bookmarks" />
{:else}
    <p>User not found.</p>
{/if}
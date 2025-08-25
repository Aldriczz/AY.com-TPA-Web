<script lang="ts">
    import type { User } from "../lib/interface/interfaces";
    import SideLayout from "../components/layouts/SideLayout.svelte";
    import ThreadReplies from "../components/layouts/ThreadReplies.svelte";

    export let user: User | null = null;
    export let id: string;
    let isLoading = true;

    $: isLoading = user ? false : true;

    const currentPath = `/threadReplies/${id}`;

    console.log("ThreadRepliesPage received id:", id);

</script>

{#if isLoading}
    <p>Loading...</p>
{:else if user}
    <SideLayout component={ThreadReplies} {user} {id} {currentPath} />
{:else}
    <p>User not found.</p>
{/if}
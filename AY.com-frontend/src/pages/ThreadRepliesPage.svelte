<script lang="ts">
    import type { User } from "../lib/interface/interfaces";
    import PageLoading from "../components/PageLoading.svelte";
    import SideLayout from "../components/layouts/SideLayout.svelte";
    import ThreadReplies from "../components/layouts/ThreadReplies.svelte";

    export let user: User | null = null;
    export let id: string;
    let isLoading = true;

    $: isLoading = user ? false : true;

    const currentPath = `/threadReplies/${id}`;

</script>

{#if isLoading}
    <PageLoading />
{:else if user}
    <SideLayout {user} {currentPath}>
      <ThreadReplies {user} {id} />
    </SideLayout>
{:else}
    <p>User not found.</p>
{/if}
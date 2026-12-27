<script lang="ts">
    import type { User } from "../lib/interface/interfaces";
    import PageLoading from "../components/PageLoading.svelte";
    import SideLayout from "../components/layouts/SideLayout.svelte";
    import CenterCommunityDetailPage from "../components/layouts/CenterCommunityDetailPage.svelte";

    export let user: User | null = null;
    export let id: string;
    let isLoading = true;
    $: isLoading = user ? false : true;

    const currentPath = `/communities/${id}`;
</script>

{#if isLoading}
    <PageLoading />
{:else if user}
    <SideLayout {user} {currentPath}>
      <CenterCommunityDetailPage {user} communityId={id} />
    </SideLayout>
{:else}
    <p>User not found.</p>
{/if}
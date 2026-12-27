<script lang="ts">
    import type { User } from "../lib/interface/interfaces";
    import PageLoading from "../components/PageLoading.svelte";
    import SideLayout from "../components/layouts/SideLayout.svelte";
    import CenterOtherProfilePage from "../components/layouts/CenterOtherProfilePage.svelte";

    export let user: User | null = null;
    export let id: string;
    let isLoading = true;
    $: isLoading = user ? false : true;

</script>

{#if isLoading}
    <PageLoading />
{:else if user}
    <SideLayout {user} currentPath={`/profile/${id}`}>
      <CenterOtherProfilePage {user} {id} />
    </SideLayout>
{:else}
    <p>User not found.</p>
{/if}
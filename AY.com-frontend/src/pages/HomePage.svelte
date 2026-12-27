<script lang="ts">
    import SideLayout from "../components/layouts/SideLayout.svelte";
    import CenterHomePage from "../components/layouts/CenterHomePage.svelte";
    import type { User } from "../lib/interface/interfaces";

    export let user: User;
</script>

<SideLayout {user} currentPath="/">
  <CenterHomePage {user} />
</SideLayout>
<script lang="ts">
  import SideLayout from "../components/layouts/SideLayout.svelte";
  import CenterCommunitiesPage from "../components/layouts/CenterCommunitiesPage.svelte";
  import type { User } from "../lib/interface/interfaces";

  export let user: User;
</script>

<SideLayout {user} currentPath="/communities">
  <CenterCommunitiesPage {user} />
</SideLayout>
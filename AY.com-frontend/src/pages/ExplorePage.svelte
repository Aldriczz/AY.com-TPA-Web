<script lang="ts">
  import SideLayout from "../components/layouts/SideLayout.svelte";
  import CenterExplorePage from "../components/layouts/CenterExplorePage.svelte";
  import type { User } from "../lib/interface/interfaces";

  export let user: User;

</script>

<SideLayout {user} currentPath="/explore">
  <CenterExplorePage {user} />
</SideLayout>
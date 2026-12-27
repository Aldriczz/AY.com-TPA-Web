<script lang="ts">
  import Logo from "./Logo.svelte";
</script>

<div class="page-loading" role="status">
  <Logo height={56} />
  <p>Loading...</p>
</div>

<style>
  .page-loading {
    display: grid;
    place-content: center;
    justify-items: center;
    gap: var(--s4);
    min-height: 100dvh;
    color: var(--text-secondary);
  }
</style>

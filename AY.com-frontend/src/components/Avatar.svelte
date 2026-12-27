<script lang="ts">
  export let src: string | null | undefined = "";
  export let name: string | null | undefined = "";
  export let size = 44;
</script>

<!-- Decorative: the person's name always stands next to it, or names the control around it. -->
{#if src}
  <img class="avatar" {src} alt="" width={size} height={size} />
{:else}
  <svg class="avatar" aria-hidden="true" width={size} height={size} viewBox="0 0 40 40">
    <text x="20" y="20.5" text-anchor="middle" dominant-baseline="central">{(name || "?").slice(0, 2).toUpperCase()}</text>
  </svg>
{/if}

<style>
  .avatar {
    display: block;
    flex: none;
    border-radius: var(--r2);
    background: var(--border-color);
    object-fit: cover;
  }

  text {
    fill: var(--text-primary);
    font-family: var(--font-head);
    font-weight: 700;
    font-size: 15px;
  }
</style>

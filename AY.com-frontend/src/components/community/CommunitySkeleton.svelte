<script lang="ts">
  export let compact = false;
</script>

<li class="community" class:compact>
  <div class="skeleton-box picture"></div>
  <div class="lines">
    <div class="skeleton-box"></div>
    <div class="skeleton-box short"></div>
    {#if !compact}<div class="skeleton-box wide"></div>{/if}
  </div>
</li>

<style>
  .community {
    display: flex;
    gap: var(--s3);
    padding: 18px 20px;
  }

  .picture {
    width: 56px;
    height: 56px;
    border-radius: var(--r2);
  }

  .compact .picture {
    width: 44px;
    height: 44px;
  }

  .lines {
    display: grid;
    flex: 1;
    align-content: center;
    gap: var(--s2);
  }

  .lines .skeleton-box {
    width: 38%;
    height: 12px;
  }

  .lines .short {
    width: 24%;
  }

  .lines .wide {
    width: 82%;
  }
</style>

<script lang="ts">
  export let compact = false;
</script>

<div class="thread" aria-hidden="true">
  <div class="head">
    <div class="skeleton-box picture"></div>
    <div class="names">
      <div class="skeleton-box"></div>
      <div class="skeleton-box short"></div>
    </div>
  </div>
  <div class="skeleton-box line"></div>
  <div class="skeleton-box line last"></div>
  {#if !compact}
    <div class="skeleton-box media"></div>
  {/if}
</div>

<style>
  .thread {
    display: grid;
    gap: var(--s3);
    padding: var(--s4) 20px 20px;
    border: 1px solid var(--border-color);
    border-radius: var(--r2);
    background: var(--bg-primary);
  }

  .head {
    display: flex;
    gap: var(--s3);
  }

  .picture {
    width: 44px;
    height: 44px;
    border-radius: var(--r2);
  }

  .names {
    display: grid;
    flex: 1;
    align-content: center;
    gap: var(--s2);
  }

  .names .skeleton-box {
    width: 38%;
    height: 12px;
  }

  .names .short {
    width: 24%;
  }

  .line {
    height: 16px;
  }

  .last {
    width: 64%;
  }

  .media {
    height: 180px;
  }
</style>

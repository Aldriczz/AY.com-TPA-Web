<script lang="ts">
  export let compact = false;
</script>

<div class="community-skeleton {compact ? "compact" : ""}">
  <div class="community-header">
    <div class="skeleton logo-skeleton"></div>

    <div class="community-info">
      <div class="skeleton name-skeleton"></div>
      <div class="detail-row">
        <div class="skeleton category-skeleton"></div>
        <div class="skeleton count-skeleton"></div>
      </div>
    </div>

    {#if !compact}
      <div class="skeleton button-skeleton"></div>
    {/if}
  </div>

  {#if !compact}
    <div class="skeleton description-skeleton"></div>
  {/if}
</div>

<style>
  .community-skeleton {
    display: flex;
    flex-direction: column;
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .community-skeleton.compact {
    padding: 12px;
  }

  .community-header {
    display: flex;
    align-items: flex-start;
    gap: 12px;
  }

  .skeleton {
    background-color: var(--bg-tertiary);
    border-radius: 4px;
    animation: pulse 1.5s infinite ease-in-out;
  }

  .logo-skeleton {
    width: 50px;
    height: 50px;
    border-radius: 12px;
    flex-shrink: 0;
  }

  .community-skeleton.compact .logo-skeleton {
    width: 40px;
    height: 40px;
    border-radius: 8px;
  }

  .community-info {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .name-skeleton {
    width: 60%;
    height: 18px;
  }

  .community-skeleton.compact .name-skeleton {
    height: 16px;
  }

  .detail-row {
    display: flex;
    gap: 8px;
  }

  .category-skeleton {
    width: 60px;
    height: 14px;
    border-radius: 12px;
  }

  .count-skeleton {
    width: 80px;
    height: 14px;
  }

  .community-skeleton.compact .category-skeleton,
  .community-skeleton.compact .count-skeleton {
    height: 12px;
  }

  .button-skeleton {
    width: 120px;
    height: 36px;
    border-radius: 9999px;
    margin-left: auto;
  }

  .description-skeleton {
    height: 48px;
    margin-top: 12px;
  }

  @keyframes pulse {
    0% { opacity: 0.6; }
    50% { opacity: 0.3; }
    100% { opacity: 0.6; }
  }
</style>
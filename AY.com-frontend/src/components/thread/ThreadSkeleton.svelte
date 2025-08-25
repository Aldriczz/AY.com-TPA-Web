<script lang="ts">
  export let compact = false;
</script>

<div class="thread skeleton">
  <div class="thread-container">
    <div class="thread-avatar skeleton-box circle"></div>
    <div class="thread-content">
      <div class="thread-header">
        <div class="thread-user-info">
          <div class="thread-username skeleton-box short"></div>
          <div class="thread-handle skeleton-box shorter"></div>
        </div>
        {#if !compact}
          <div class="thread-menu skeleton-box dot-circle"></div>
        {/if}
      </div>
      <div class="thread-text skeleton-box"></div>
      <div class="thread-text skeleton-box"></div>
      <div class="thread-text skeleton-box half-width"></div>

      {#if !compact}
        <div class="media-placeholder skeleton-box"></div>
      {/if}

      <div class="thread-actions">
        <div class="action-placeholder">
          <div class="action-icon skeleton-box small-circle"></div>
          <div class="action-count skeleton-box tiny"></div>
        </div>
        <div class="action-placeholder">
          <div class="action-icon skeleton-box small-circle"></div>
          <div class="action-count skeleton-box tiny"></div>
        </div>
        <div class="action-placeholder">
          <div class="action-icon skeleton-box small-circle"></div>
          <div class="action-count skeleton-box tiny"></div>
        </div>
        <div class="action-placeholder">
          <div class="action-icon skeleton-box small-circle"></div>
          <div class="action-count skeleton-box tiny"></div>
        </div>
      </div>
    </div>
  </div>
</div>

<style>
  .thread {
    display: flex;
    padding: 14px 16px;
    border-bottom: 1px solid var(--border-color, #eff3f4);
    width: 100%;
  }

  .thread-container {
    display: flex;
    width: 100%;
  }

  .skeleton {
    opacity: 0.7;
  }

  .thread-avatar {
    margin-right: 12px;
    flex-shrink: 0;
  }

  .thread-content {
    flex: 1;
    min-width: 0;
  }

  .thread-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 8px;
  }

  .thread-user-info {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .skeleton-box {
    background-color: var(--bg-secondary, #f7f9f9);
    border-radius: 4px;
    margin-bottom: 8px;
    height: 16px;
    animation: pulse 2s infinite ease-in-out;
  }

  .circle {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    margin-right: 12px;
  }

  .dot-circle {
    width: 24px;
    height: 24px;
    border-radius: 50%;
  }

  .small-circle {
    width: 18px;
    height: 18px;
    border-radius: 50%;
  }

  .short {
    width: 120px;
  }

  .shorter {
    width: 80px;
  }

  .tiny {
    width: 20px;
    height: 12px;
  }

  .half-width {
    width: 50%;
  }

  .media-placeholder {
    width: 100%;
    height: 150px;
    border-radius: 16px;
    margin: 12px 0;
  }

  .thread-actions {
    display: flex;
    justify-content: space-between;
    max-width: 425px;
    margin-top: 12px;
  }

  .action-placeholder {
    display: flex;
    align-items: center;
    gap: 4px;
  }

  @keyframes pulse {
    0% {
      opacity: 0.6;
    }
    50% {
      opacity: 0.3;
    }
    100% {
      opacity: 0.6;
    }
  }
</style>
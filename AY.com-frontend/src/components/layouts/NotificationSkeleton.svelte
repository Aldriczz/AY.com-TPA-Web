<script>
  export let count = 5;
</script>

<div class="notification-skeleton">
  {#each Array(count) as _, index (index)}
    <div class="notification-item skeleton">
      <div class="notification-content">
        <div class="notification-icon skeleton-box circle small"></div>
        <div class="notification-avatar skeleton-box circle"></div>
        <div class="notification-details">
          <div class="notification-user">
            <span class="username skeleton-box short"></span>
          </div>
          <span class="user-handle skeleton-box shorter"></span>
          <div class="notification-message skeleton-box"></div>
          <div class="notification-message skeleton-box half-width"></div>
          <div class="notification-time skeleton-box very-short"></div>
        </div>
      </div>
    </div>
  {/each}
</div>

<style>
  .notification-skeleton {
    width: 100%;
  }

  .notification-item {
    padding: 15px;
    border-bottom: 1px solid var(--border-color, #2F3336);
  }

  .notification-content {
    position: relative;
    display: flex;
  }

  .notification-icon {
    width: 18px;
    height: 18px;
    margin-right: 10px;
    margin-top: 10px;
  }

  .notification-avatar {
    width: 40px;
    height: 40px;
    margin-right: 10px;
  }

  .notification-details {
    flex: 1;
    min-width: 0;
  }

  .notification-user {
    margin-bottom: 2px;
  }

  .username {
    margin-bottom: 4px;
    display: block;
  }

  .user-handle {
    margin-bottom: 6px;
    display: block;
  }

  .notification-message {
    margin-bottom: 8px;
  }

  .notification-time {
    margin-top: 4px;
  }

  .skeleton {
    opacity: 0.7;
  }

  .skeleton-box {
    background-color: var(--bg-secondary, #16181c);
    border-radius: 4px;
    height: 16px;
    animation: pulse 1.5s infinite ease-in-out;
  }

  .circle {
    border-radius: 50%;
  }

  .small {
    width: 18px;
    height: 18px;
  }

  .short {
    width: 120px;
  }

  .shorter {
    width: 80px;
  }

  .very-short {
    width: 60px;
  }

  .half-width {
    width: 50%;
  }

  @keyframes pulse {
    0%, 100% {
      opacity: 0.6;
    }
    50% {
      opacity: 0.3;
    }
  }
</style>
<script>
  import { onMount } from "svelte";

  export let type = "info";
  export let message = "";
  export let autoDismiss = true;
  export let dismissTime = 5000;

  let visible = true;

  const getIcon = () => {
    switch(type) {
      case "success": return "✓";
      case "warning": return "⚠";
      case "error": return "✕";
      default: return "ℹ";
    }
  };

  const closeAlert = () => {
    visible = false;
  };

  onMount(() => {
    if (autoDismiss && message) {
      const timer = setTimeout(() => {
        closeAlert();
      }, dismissTime);

      return () => clearTimeout(timer);
    }
  });
</script>

<style>
  .alert {
    padding: 1rem 1.25rem;
    margin-bottom: 1.25rem;
    border-radius: 0.5rem;
    display: flex;
    align-items: center;
    gap: 0.75rem;
    font-size: 0.95rem;
    line-height: 1.5;
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
    border-left: 4px solid;
    animation: slideIn 0.3s ease-out;
    width: 100%;
    box-sizing: border-box;
    position: relative;
  }

  @keyframes slideIn {
    from { opacity: 0; transform: translateY(-10px); }
    to { opacity: 1; transform: translateY(0); }
  }

  @keyframes slideOut {
    from { opacity: 1; transform: translateY(0); }
    to { opacity: 0; transform: translateY(-10px); }
  }

  .closing {
    animation: slideOut 0.3s ease-out forwards;
  }

  .icon {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    height: 24px;
    border-radius: 50%;
    font-weight: bold;
    flex-shrink: 0;
  }

  .close-btn {
    position: absolute;
    right: 10px;
    top: 10px;
    background: transparent;
    border: none;
    cursor: pointer;
    font-size: 18px;
    line-height: 1;
    color: currentColor;
    opacity: 0.6;
    padding: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    height: 24px;
  }

  .close-btn:hover {
    opacity: 1;
  }

  .alert-info {
    background-color: #e0f2fe;
    color: #0369a1;
    border-left-color: #0ea5e9;
  }

  .alert-info .icon {
    background-color: #0ea5e9;
    color: white;
  }

  .alert-success {
    background-color: #dcfce7;
    color: #166534;
    border-left-color: #22c55e;
  }

  .alert-success .icon {
    background-color: #22c55e;
    color: white;
  }

  .alert-warning {
    background-color: #fef9c3;
    color: #854d0e;
    border-left-color: #eab308;
  }

  .alert-warning .icon {
    background-color: #eab308;
    color: white;
  }

  .alert-error {
    background-color: #fee2e2;
    color: #b91c1c;
    border-left-color: #ef4444;
  }

  .alert-error .icon {
    background-color: #ef4444;
    color: white;
  }

  @media (prefers-color-scheme: dark) {
    .alert-info {
      background-color: rgba(14, 165, 233, 0.15);
      color: #7dd3fc;
    }

    .alert-success {
      background-color: rgba(34, 197, 94, 0.15);
      color: #86efac;
    }

    .alert-warning {
      background-color: rgba(234, 179, 8, 0.15);
      color: #fde047;
    }

    .alert-error {
      background-color: rgba(239, 68, 68, 0.15);
      color: #fca5a5;
    }
  }

  @media (max-width: 640px) {
    .alert {
      padding: 0.75rem 1rem;
      font-size: 0.875rem;
    }

    .icon {
      width: 20px;
      height: 20px;
      font-size: 0.875rem;
    }
  }

  @media (max-width: 480px) {
    .alert {
      padding: 0.625rem 0.875rem;
      gap: 0.5rem;
    }
  }
</style>

{#if message && visible}
  <div class="alert alert-{type}" role="alert">
    <span class="icon" aria-hidden="true">{getIcon()}</span>
    <span>{message}</span>
    <button type="button" class="close-btn" on:click={closeAlert} aria-label="Close">×</button>
  </div>
{/if}

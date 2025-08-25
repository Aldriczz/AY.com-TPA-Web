<script lang="ts">
  export let type: "button" | "submit" | "reset" = "button";
  export let disabled: boolean = false;
  export let variant: "primary" | "secondary" | "danger" = "primary";
  export let size: "small" | "medium" | "large" = "medium";
  export let fullWidth: boolean = false;
</script>

<style>
  .button {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    border-radius: 0.375rem;
    font-weight: 500;
    cursor: pointer;
    border: none;
    transition: all 0.2s ease;
    position: relative;
    overflow: hidden;
    font-family: inherit;
    letter-spacing: 0.01em;
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  .button::after {
    content: '';
    position: absolute;
    width: 100%;
    height: 100%;
    top: 0;
    left: 0;
    pointer-events: none;
    background-image: radial-gradient(circle, #fff 10%, transparent 10.01%);
    background-repeat: no-repeat;
    background-position: 50%;
    transform: scale(10, 10);
    opacity: 0;
    transition: transform 0.3s, opacity 0.5s;
  }

  .button:active::after {
    transform: scale(0, 0);
    opacity: 0.3;
    transition: 0s;
  }

  .button:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  .button:disabled::after {
    display: none;
  }

  .button-small {
    padding: 0.375rem 0.75rem;
    font-size: 0.875rem;
  }

  .button-medium {
    padding: 0.625rem 1.25rem;
    font-size: 0.95rem;
  }

  .button-large {
    padding: 0.75rem 1.5rem;
    font-size: 1rem;
  }

  .button-full-width {
    width: 100%;
  }

  .button-primary {
    background-color: var(--accent-color);
    color: var(--text-primary);
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
  }
  .button-primary:hover {
    background-color: #1a8cd8;
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  }
</style>

<button
  {type}
  {disabled}
  class="button button-{size}"
  class:button-primary={variant === "primary"}
  class:button-secondary={variant === "secondary"}
  class:button-danger={variant === "danger"}
  class:button-full-width={fullWidth}
  on:click
>
  <slot />
</button>
<script>
  export let title = "";
  export let icon = "";
  export let value = "";
  export let description = "";
  export let label = "";
  export let size = "medium"; // small, medium, large
  export let elevation = "medium"; // low, medium, high

  $: sizeClass = `card-${size}`;
  $: elevationClass = `card-${elevation}`;
</script>

<style>
  .card {
    background-color: var(--bg-primary);
    border-radius: 0.75rem;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
    transition: transform 0.2s ease, box-shadow 0.2s ease;
  }

  .card:hover {
    transform: translateY(-3px);
    box-shadow: 0 4px 6px rgba(0, 0, 0, 0.05);
  }

  .card-low {
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
  }

  .card-medium {
    box-shadow: 0 4px 6px rgba(0, 0, 0, 0.08);
  }

  .card-high {
    box-shadow: 0 10px 15px rgba(0, 0, 0, 0.1);
  }

  .card-small {
    padding: 1rem;
  }

  .card-medium {
    padding: 1.5rem;
  }

  .card-large {
    padding: 2rem;
  }

  .card-title {
    font-size: 1.25rem;
    font-weight: 600;
    margin-bottom: 1rem;
    color: var(--text-primary);
    position: relative;
    padding-bottom: 0.5rem;
  }

  /* .card-title::after {
    content: '';
    position: absolute;
    bottom: 0;
    left: 0;
    width: 3rem;
    height: 3px;
    background-color: #646cff;
    border-radius: 3px;
  } */

  .icon {
    font-size: 2rem;
    margin-bottom: 1rem;
  }

  .value {
    font-size: 1.75rem;
    font-weight: 700;
    color: #111827;
    margin-bottom: 0.25rem;
  }

  .description {
    font-size: 1rem;
    color: #4b5563;
    margin-bottom: 0.25rem;
  }

  .label {
    font-size: 0.875rem;
    color: #6b7280;
  }

  @media (prefers-color-scheme: dark) {
    .card {
      background-color: #1a1a1a;
      box-shadow: 0 1px 3px rgba(0, 0, 0, 0.2);
    }

    .card:hover {
      box-shadow: 0 4px 6px rgba(0, 0, 0, 0.3);
    }

    .card-title, .value {
      color: rgba(255, 255, 255, 0.87);
    }

    .description, .label {
      color: rgba(255, 255, 255, 0.6);
    }
  }
</style>

<div class="card {sizeClass} {elevationClass}">
  {#if title}
    <h3 class="card-title">{title}</h3>
  {/if}

  {#if icon}
    <div class="icon">{@html icon}</div>
  {/if}

  {#if value}
    <div class="value">{value}</div>
  {/if}

  {#if description}
    <div class="description">{description}</div>
  {/if}

  {#if label}
    <div class="label">{label}</div>
  {/if}

  <slot />
</div>

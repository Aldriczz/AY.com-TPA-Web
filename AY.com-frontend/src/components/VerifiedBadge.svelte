<script lang="ts">
  export let size: "small" | "medium" | "large" = "medium";
</script>

<span class="verified-badge {size}">
  <svg viewBox="0 0 24 24" role="img" aria-label="Verified account">
    <path class="plate" d="M7 2h17l-7 20H0Z"></path>
    <path class="tick" d="M6.5 12.5l4 4 7-9"></path>
  </svg>
</span>

<style>
  .verified-badge {
    display: inline-flex;
    flex: none;
  }

  svg {
    width: 16px;
    height: 16px;
  }

  .medium svg {
    width: 20px;
    height: 20px;
  }

  .large svg {
    width: 26px;
    height: 26px;
  }

  .plate {
    fill: var(--accent-color);
  }

  .tick {
    fill: none;
    stroke: var(--on-accent);
    stroke-width: 3;
  }
</style>

<script lang="ts">
  export let type: "button" | "submit" | "reset" = "button";
  export let disabled: boolean = false;
  export let variant: "primary" | "secondary" | "danger" = "primary";
  export let size: "small" | "medium" | "large" = "medium";
  export let fullWidth: boolean = false;
</script>

<button
  {type}
  {disabled}
  class="btn"
  class:primary={variant === "primary"}
  class:danger={variant === "danger"}
  class:small={size === "small"}
  class:full={fullWidth}
  on:click
>
  <slot />
</button>

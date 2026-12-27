<script lang="ts">
  import Icon from "./Icon.svelte";
  import { theme, toggleTheme, initializeTheme } from "../lib/store/themeStore";
  import { onMount } from "svelte";

  let isDarkMode: boolean;

  theme.subscribe(value => {
    isDarkMode = value === "dark";
  });
  onMount(() => {
    const unsubscribe = theme.subscribe(value => {
      isDarkMode = value === "dark";
    });

    initializeTheme();

    return () => unsubscribe();
  });
</script>

<button
  type="button"
  on:click={toggleTheme}
  class="btn small"
  aria-label={isDarkMode ? "Switch to light mode" : "Switch to dark mode"}
>
  <Icon name={isDarkMode ? "sun" : "moon"} size={18} />
  <span>{isDarkMode ? "Light mode" : "Dark mode"}</span>
</button>

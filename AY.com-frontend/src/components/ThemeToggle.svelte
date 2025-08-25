<script lang="ts">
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

<div class="theme-toggle">
  <button
    type="button"
    on:click={toggleTheme}
    class="toggle-button"
    aria-label={isDarkMode ? "Switch to light mode" : "Switch to dark mode"}
  >
    {#if isDarkMode}
      <div class="icon">
        <svg viewBox="0 0 24 24" aria-hidden="true">
          <g><path d="M12 18c-3.309 0-6-2.691-6-6s2.691-6 6-6 6 2.691 6 6-2.691 6-6 6zm0-10c-2.206 0-4 1.794-4 4s1.794 4 4 4 4-1.794 4-4-1.794-4-4-4zm0-4c-.552 0-1-.448-1-1V1c0-.552.448-1 1-1s1 .448 1 1v2c0 .552-.448 1-1 1zm0 20c-.552 0-1-.448-1-1v-2c0-.552.448-1 1-1s1 .448 1 1v2c0 .552-.448 1-1 1zm10-10c0-.552.448-1 1-1h2c.552 0 1 .448 1 1s-.448 1-1 1h-2c-.552 0-1-.448-1-1zM1 12c0-.552.448-1 1-1h2c.552 0 1 .448 1 1s-.448 1-1 1H2c-.552 0-1-.448-1-1zm16.95-8.364l1.414-1.414c.39-.39 1.024-.39 1.414 0 .39.39.39 1.024 0 1.414l-1.414 1.414c-.39.39-1.024.39-1.414 0-.39-.39-.39-1.024 0-1.414zM5.636 19.95l1.414-1.414c.39-.39 1.024-.39 1.414 0 .39.39.39 1.024 0 1.414l-1.414 1.414c-.39.39-1.024.39-1.414 0-.39-.39-.39-1.024 0-1.414zm0-16.314c.39-.39 1.024-.39 1.414 0 .39.39.39 1.024 0 1.414l-1.414 1.414c-.39.39-1.024.39-1.414 0-.39-.39-.39-1.024 0-1.414l1.414-1.414zm14.314 14.314c.39-.39 1.024-.39 1.414 0 .39.39.39 1.024 0 1.414l-1.414 1.414c-.39.39-1.024.39-1.414 0-.39-.39-.39-1.024 0-1.414l1.414-1.414z"></path></g>
        </svg>
      </div>
      <span>Light mode</span>
    {:else}
      <div class="icon">
        <svg viewBox="0 0 24 24" aria-hidden="true">
          <g><path d="M9.37 5.51c-.18.64-.27 1.31-.27 1.99 0 4.08 3.32 7.4 7.4 7.4.68 0 1.35-.09 1.99-.27C17.45 17.19 14.93 19 12 19c-3.86 0-7-3.14-7-7 0-2.93 1.81-5.45 4.37-6.49zM12 3c-4.97 0-9 4.03-9 9s4.03 9 9 9 9-4.03 9-9c0-.46-.04-.92-.1-1.36-.98 1.37-2.58 2.26-4.4 2.26-2.98 0-5.4-2.42-5.4-5.4 0-1.81.89-3.42 2.26-4.4-.44-.06-.9-.1-1.36-.1z"></path></g>
        </svg>
      </div>
      <span>Dark mode</span>
    {/if}
  </button>
</div>

<style>
  .theme-toggle {
    padding: 16px 0;
  }

  .toggle-button {
    display: flex;
    align-items: center;
    background: none;
    border: none;
    color: var(--text-primary);
    font-size: 15px;
    cursor: pointer;
    padding: 12px;
    width: 100%;
    border-radius: 9999px;
    transition: background-color 0.2s;
    text-align: left;
  }

  .toggle-button:hover {
    background-color: var(--hover-bg);
  }

  .icon {
    display: flex;
    margin-right: 12px;
  }

  .icon svg {
    width: 20px;
    height: 20px;
    fill: currentColor;
  }
</style>
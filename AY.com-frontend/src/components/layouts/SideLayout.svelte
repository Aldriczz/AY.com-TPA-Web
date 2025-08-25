<script lang="ts">
  import { onMount } from "svelte";
  import type { SvelteComponent } from "svelte";
  import type { User } from "../../lib/interface/interfaces";
  import { auth } from "../../lib/api/auth";
  import { navigate } from "svelte-routing";
  import darkThemeLogo from "../../assets/dark_theme_logo.jpg";
  import lightThemeLogo from "../../assets/light_theme_logo.jpg";
  import ThreadComposer from "../thread/ThreadComposer.svelte";
  import ThemeToggle from "../ThemeToggle.svelte";
  import { theme } from "../../lib/store/themeStore";
    import { userAPI } from "../../lib/api/user";
    import VerifiedBadge from "../VerifiedBadge.svelte";

  export let component: typeof SvelteComponent;
  export let user: User;
  export let currentPath: string = "/";
  export let rightSideActive: boolean = true;

  let showProfileMenu = false;
  let showThreadComposer = false;
  let showMobileNav = false;
  let darkMode: boolean;
  let topThreeUsers : User[];

  theme.subscribe(value => {
    darkMode = value === "dark";
  });

  $: isHome = currentPath === "/";
  $: isProfile = currentPath === "/profile";
  $: isBookmarks = currentPath === "/bookmarks";
  $: isNotifications = currentPath === "/notifications";
  $: isCommunities = currentPath === "/communities";
  $: isMessage = currentPath === "/messages";
  $: isExplore = currentPath === "/explore";
  $: isAdmin = user?.is_admin || false;

  const toggleProfileMenu = () => {
    showProfileMenu = !showProfileMenu;
  };

  const toggleMobileNav = () => {
    showMobileNav = !showMobileNav;
  };

  const handleClickOutside = (event : MouseEvent) => {
    const profileArea = document.querySelector(".user-profile");
    const menuArea = document.querySelector(".profile-menu-popup");

    if (showProfileMenu && profileArea && menuArea &&
        !profileArea.contains(event.target) &&
        !menuArea.contains(event.target)) {
      showProfileMenu = false;
      showThreadComposer = false;
    }

    const mobileNav = document.querySelector(".mobile-nav-menu");
    const mobileButton = document.querySelector(".mobile-menu-button");

    if (showMobileNav && mobileNav && mobileButton &&
        !mobileNav.contains(event.target) &&
        !mobileButton.contains(event.target)) {
      showMobileNav = false;
    }
  };

  const navigateTo = (path: string) => {
    navigate(path);
    currentPath = path;
    showMobileNav = false;
  };

  async function loadTopThreeUsersByFollowers() {
    try {
      const response = await userAPI.getTopThreeUsersByFollowers();
      if (response.success) {
        topThreeUsers = response.data;
      } else {
        console.error("Failed to load top three users:", response.message);
      }
    } catch (error) {
      console.error("Error fetching top three users:", error);
    }
  }

  onMount(() => {
    loadTopThreeUsersByFollowers();
    document.addEventListener("click", handleClickOutside);

    currentPath = window.location.pathname;
    return () => {
      document.removeEventListener("click", handleClickOutside);
    };
  });

  interface Trend {
    title: string;
    tweets?: string;
    category: string;
  }

  const trends: Trend[] = [
    { title: "Puji", tweets: "9,574", category: "Trending in Indonesia" },
    { title: "#readyseekInspirasi", category: "Trending in Indonesia" },
    { title: "Trump", tweets: "195K", category: "Politics" },
    { title: "#MCT93", tweets: "75K", category: "Entertainment" }
  ];
</script>

<div class="app-container {darkMode ? "dark-theme" : "light-theme"}">
  <header class="mobile-header">
    <button type="button" class="mobile-menu-button" on:click={toggleMobileNav}>
      {#if !showMobileNav}
        <svg viewBox="0 0 24 24" aria-hidden="true">
          <g><path d="M3 12c0-1.1.9-2 2-2s2 .9 2 2-.9 2-2 2-2-.9-2-2zm9 2c1.1 0 2-.9 2-2s-.9-2-2-2-2 .9-2 2 .9 2 2 2zm7 0c1.1 0 2-.9 2-2s-.9-2-2-2-2 .9-2 2 .9 2 2 2z"></path></g>
        </svg>
      {:else}
        <svg viewBox="0 0 24 24" aria-hidden="true">
          <g><path d="M10.59 12L4.54 5.96l1.42-1.42L12 10.59l6.04-6.05 1.42 1.42L13.41 12l6.05 6.04-1.42 1.42L12 13.41l-6.04 6.05-1.42-1.42L10.59 12z"></path></g>
        </svg>
      {/if}
    </button>

    <div class="mobile-logo">
      {#if darkMode}
        <img src={darkThemeLogo} alt="Logo" class="logo">
      {:else}
        <img src={lightThemeLogo} alt="Logo" class="logo">
      {/if}
    </div>

    <div class="mobile-user">
      <div class="avatar small" on:click={toggleProfileMenu}>
        {#if user?.profile_picture_url}
          <img src={user?.profile_picture_url} alt="User" />
        {:else}
          {user?.name.slice(0, 2).toUpperCase()}
        {/if}
      </div>
    </div>
  </header>

  <nav class="nav-column" class:mobile-nav-open={showMobileNav}>
    <div class="nav-content">
      <div class="nav-header">
        {#if darkMode}
          <img src={darkThemeLogo} alt="Logo" class="logo">
        {:else}
          <img src={lightThemeLogo} alt="Logo" class="logo">
        {/if}
      </div>

      <ul class="nav-menu {showMobileNav ? "mobile-nav-menu" : ""}">
        <li class="nav-item {isHome ? "active" : ""}" on:click={() => navigateTo("/")}>
          <div class="nav-icon">
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <g><path d="M12 9c-2.209 0-4 1.791-4 4s1.791 4 4 4 4-1.791 4-4-1.791-4-4-4zm0 6c-1.105 0-2-.895-2-2s.895-2 2-2 2 .895 2 2-.895 2-2 2zm0-13.304L.622 8.807l1.06 1.696L3 9.679V19.5C3 20.881 4.119 22 5.5 22h13c1.381 0 2.5-1.119 2.5-2.5V9.679l1.318.824 1.06-1.696L12 1.696zM19 19.5c0 .276-.224.5-.5.5h-13c-.276 0-.5-.224-.5-.5V8.429l7-4.375 7 4.375V19.5z"></path></g>
            </svg>
          </div>
          <span>Home</span>
        </li>
        <li class="nav-item {isExplore ? "active" : ""}" on:click={() => navigateTo("/explore")}>
          <div class="nav-icon">
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <g><path d="M10.09 3.098L9.72 7h5.99l.39-4.089 1.99.187L17.72 7h3.78v2h-3.97l-.56 6h3.53v2h-3.72l-.38 4.089-1.99-.187.36-3.902H8.78l-.38 4.089-1.99-.187L6.77 17H2.5v-2h4.46l.56-6H3.5V7h4.21l.39-4.089 1.99.187zM14.96 15l.56-6H9.53l-.56 6h5.99z"></path></g>
            </svg>
          </div>
          <span>Explore</span>
        </li>
        <li class="nav-item {isNotifications ? "active" : ""}" on:click={() => navigateTo("/notifications")}>
          <div class="nav-icon">
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <g><path d="M19.993 9.042C19.48 5.017 16.054 2 11.996 2s-7.49 3.021-7.999 7.051L2.866 18H7.1c.463 2.282 2.481 4 4.9 4s4.437-1.718 4.9-4h4.236l-1.143-8.958zM12 20c-1.306 0-2.417-.835-2.829-2h5.658c-.412 1.165-1.523 2-2.829 2zm-6.866-4l.847-6.698C6.364 6.272 8.941 4 11.996 4s5.627 2.268 6.013 5.295L18.864 16H5.134z"></path></g>
            </svg>
          </div>
          <span>Notifications</span>
        </li>
        <li class="nav-item {isMessage ? "active" : ""}" on:click={() => navigateTo("/messages")}>
          <div class="nav-icon">
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <g><path d="M1.998 5.5c0-1.381 1.119-2.5 2.5-2.5h15c1.381 0 2.5 1.119 2.5 2.5v13c0 1.381-1.119 2.5-2.5 2.5h-15c-1.381 0-2.5-1.119-2.5-2.5v-13zm2.5-.5c-.276 0-.5.224-.5.5v2.764l8 3.638 8-3.636V5.5c0-.276-.224-.5-.5-.5h-15zm15.5 5.463l-8 3.636-8-3.638V18.5c0 .276.224.5.5.5h15c.276 0 .5-.224.5-.5v-8.037z"></path></g>
            </svg>
          </div>
          <span>Messages</span>
        </li>
        <li class="nav-item {isBookmarks ? "active" : ""}" on:click={() => navigateTo("/bookmarks")}>
          <div class="nav-icon">
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <g><path d="M4 4.5C4 3.12 5.119 2 6.5 2h11C18.881 2 20 3.12 20 4.5v18.44l-8-5.71-8 5.71V4.5zM6.5 4c-.276 0-.5.22-.5.5v14.56l6-4.29 6 4.29V4.5c0-.28-.224-.5-.5-.5h-11z"></path></g>
            </svg>
          </div>
          <span>Bookmarks</span>
        </li>
        <li class="nav-item {isCommunities ? "active" : ""}" on:click={() => navigateTo("/communities")}>
          <div class="nav-icon">
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <g><path d="M7.501 19.917L7.471 21H.472l.029-1.027c.184-6.618 3.736-8.977 7-8.977.963 0 1.95.212 2.87.672a9.115 9.115 0 0 0 1.227-.673c.542-.38 1.129-.79 1.903-.893a2.923 2.923 0 0 0-.196-.79c-.299-.807-.867-1.328-1.469-1.577a2.095 2.095 0 0 0-.484-.099l-.024-.002a1.8 1.8 0 0 0-.143-.008c-1.079 0-1.92.527-2.855 1.579-.095.15-.304.227-.511.178-.206-.049-.336-.236-.288-.44.077-.327.263-.646.466-.921C10.523 6.255 12.46 4.002 15 4.002c.996 0 1.88.272 2.575.792 1.156.864 1.89 2.402 1.92 4.192.041 2.345-1.388 4.509-3.397 5.984.39 1.243 1.321 3.08 3.474 3.915a.55.55 0 0 1 .319.55c-.022.182-.157.336-.36.392a.544.544 0 0 1-.5-.056c-2.97-2.011-4.118-4.729-4.468-6.048a8.976 8.976 0 0 1-2.562.347c-3.264 0-6.153 2.598-6.5 8.848zm6.631-7.921c.585 1.319 1.805 3.439 3.913 4.777-.59-.796-.960-1.647-1.180-2.457a.245.245 0 0 1 .119-.29 6.981 6.981 0 0 0 3.142-4.741c-.257-1.966-1.229-2.503-1.625-2.669-.444-.186-.938-.294-1.459-.3-1.765.029-3.423 2.202-3.991 5.121a.25.25 0 0 1-.075.145 1.643 1.643 0 0 1 .156.414h.001v.001zm-4.132.389a6.354 6.354 0 0 0-2.5-.705c-2.25 0-5.056 1.507-5.272 7.122 0 .01-.9.752.292.752h3.903c.299-5.816 2.293-7.134 3.577-7.17v.001z"></path></g>
            </svg>
          </div>
          <span>Communities</span>
        </li>
        <li class="nav-item {isProfile ? "active" : ""}" on:click={() => navigateTo("/profile")}>
          <div class="nav-icon">
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <g><path d="M5.651 19h12.698c-.337-1.8-1.023-3.21-1.945-4.19C15.318 13.65 13.838 13 12 13s-3.317.65-4.404 1.81c-.922.98-1.608 2.39-1.945 4.19zm.486-5.56C7.627 11.85 9.648 11 12 11s4.373.85 5.863 2.44c1.477 1.58 2.366 3.8 2.632 6.46l.11 1.1H3.395l.11-1.1c.266-2.66 1.155-4.88 2.632-6.46zM12 4c-1.105 0-2 .9-2 2s.895 2 2 2 2-.9 2-2-.895-2-2-2zM8 6c0-2.21 1.791-4 4-4s4 1.79 4 4-1.791 4-4 4-4-1.79-4-4z"></path></g>
            </svg>
          </div>
          <span>Profile</span>
        </li>
        {#if isAdmin}
        <li class="nav-item {isAdmin ? "active" : ""}" on:click={() => navigateTo("/admin")}>
          <div class="nav-icon">
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <g><path d="M5.651 19h12.698c-.337-1.8-1.023-3.21-1.945-4.19C15.318 13.65 13.838 13 12 13s-3.317.65-4.404 1.81c-.922.98-1.608 2.39-1.945 4.19zm.486-5.56C7.627 11.85 9.648 11 12 11s4.373.85 5.863 2.44c1.477 1.58 2.366 3.8 2.632 6.46l.11 1.1H3.395l.11-1.1c.266-2.66 1.155-4.88 2.632-6.46zM12 4c-1.105 0-2 .9-2 2s.895 2 2 2 2-.9 2-2-.895-2-2-2zM8 6c0-2.21 1.791-4 4-4s4 1.79 4 4-1.791 4-4 4-4-1.79-4-4z"></path></g>
            </svg>
          </div>
          <span>Admin</span>
        </li>
        {/if}
      </ul>

      <button class="post-button" type="button" on:click={() => {showThreadComposer = !showThreadComposer;}}>
        <span class="btn-text">Post</span>
        <span class="btn-icon">+</span>
      </button>

      <div class="user-profile" on:click={(event) => {toggleProfileMenu(); event.stopPropagation();}}>
        {#if user?.profile_picture_url}
          <img src={user?.profile_picture_url} alt="User Avatar" class="avatar" />
        {:else}
          <div class="avatar">{user?.name?.slice(0, 2).toUpperCase()}</div>
        {/if}
        <div class="user-info">
          <div class="user-name">{user?.name}</div>
          <div class="user-handle">@{user?.username}</div>
        </div>
        <div class="menu-dots">•••</div>
      </div>

      {#if showProfileMenu}
        <div class="profile-menu-popup">
          <ul class="menu-items">
            <li class="menu-item"><button type="button" on:click={()=>{navigate("/settings");}}>Account settings</button></li>
            <li class="menu-item logout">
              <button type="button" on:click={() => auth.logout()}>Log out @{user?.username}</button>
            </li>
          </ul>
        </div>
      {/if}
    </div>
  </nav>

  <div class="mobile-bottom-nav">
    <div class="mobile-nav-item {isHome ? "active" : ""}" on:click={() => navigateTo("/")}>
      <svg viewBox="0 0 24 24" aria-hidden="true">
        <g><path d="M12 9c-2.209 0-4 1.791-4 4s1.791 4 4 4 4-1.791 4-4-1.791-4-4-4zm0 6c-1.105 0-2-.895-2-2s.895-2 2-2 2 .895 2 2-.895 2-2 2zm0-13.304L.622 8.807l1.06 1.696L3 9.679V19.5C3 20.881 4.119 22 5.5 22h13c1.381 0 2.5-1.119 2.5-2.5V9.679l1.318.824 1.06-1.696L12 1.696zM19 19.5c0 .276-.224.5-.5.5h-13c-.276 0-.5-.224-.5-.5V8.429l7-4.375 7 4.375V19.5z"></path></g>
      </svg>
    </div>
    <div class="mobile-nav-item">
      <svg viewBox="0 0 24 24" aria-hidden="true">
        <g><path d="M10.09 3.098L9.72 7h5.99l.39-4.089 1.99.187L17.72 7h3.78v2h-3.97l-.56 6h3.53v2h-3.72l-.38 4.089-1.99-.187.36-3.902H8.78l-.38 4.089-1.99-.187L6.77 17H2.5v-2h4.46l.56-6H3.5V7h4.21l.39-4.089 1.99.187zM14.96 15l.56-6H9.53l-.56 6h5.99z"></path></g>
      </svg>
    </div>
    <div class="mobile-nav-item mobile-post-button" on:click={() => {showThreadComposer = !showThreadComposer;}}>
      <svg viewBox="0 0 24 24" aria-hidden="true">
        <g><path d="M23 3c-6.62-.1-10.38 2.421-13.05 6.03C7.29 12.61 6 17.331 6 22h2c0-3.979 1.014-7.29 2.55-9.642C12.281 9.88 15.045 7.5 20 7.5V10c0 .55.45 1 1 1h2v-7c0-.55-.45-1-1-1h-7z" fill="currentColor"></path></g>
      </svg>
    </div>
    <div class="mobile-nav-item {isBookmarks ? "active" : ""}" on:click={() => navigateTo("/bookmarks")}>
      <svg viewBox="0 0 24 24" aria-hidden="true">
        <g><path d="M4 4.5C4 3.12 5.119 2 6.5 2h11C18.881 2 20 3.12 20 4.5v18.44l-8-5.71-8 5.71V4.5zM6.5 4c-.276 0-.5.22-.5.5v14.56l6-4.29 6 4.29V4.5c0-.28-.224-.5-.5-.5h-11z"></path></g>
      </svg>
    </div>
    <div class="mobile-nav-item {isProfile ? "active" : ""}" on:click={() => navigateTo("/profile")}>
      <svg viewBox="0 0 24 24" aria-hidden="true">
        <g><path d="M5.651 19h12.698c-.337-1.8-1.023-3.21-1.945-4.19C15.318 13.65 13.838 13 12 13s-3.317.65-4.404 1.81c-.922.98-1.608 2.39-1.945 4.19zm.486-5.56C7.627 11.85 9.648 11 12 11s4.373.85 5.863 2.44c1.477 1.58 2.366 3.8 2.632 6.46l.11 1.1H3.395l.11-1.1c.266-2.66 1.155-4.88 2.632-6.46zM12 4c-1.105 0-2 .9-2 2s.895 2 2 2 2-.9 2-2-.895-2-2-2zM8 6c0-2.21 1.791-4 4-4s4 1.79 4 4-1.791 4-4 4-4-1.79-4-4z"></path></g>
      </svg>
    </div>
  </div>

  {#if showThreadComposer}
    <div class="modal-overlay" on:click={() => (showThreadComposer = false)}>
      <div class="thread-composer-menu-popup" on:click={(event) => event.stopPropagation()}>
        <ThreadComposer {user} />
      </div>
    </div>
  {/if}

  <div class="content-column">
    <svelte:component this={component} {user} {...$$restProps} />
  </div>

  {#if rightSideActive}
    <aside class="sidebar-column">
      <div class="sidebar-content">
        <div class="search-container">
          <div class="search-input">
            <svg viewBox="0 0 24 24" aria-hidden="true" class="search-icon">
              <g><path d="M10.25 3.75c-3.59 0-6.5 2.91-6.5 6.5s2.91 6.5 6.5 6.5c1.795 0 3.419-.726 4.596-1.904 1.178-1.177 1.904-2.801 1.904-4.596 0-3.59-2.91-6.5-6.5-6.5zm-8.5 6.5c0-4.694 3.806-8.5 8.5-8.5s8.5 3.806 8.5 8.5c0 1.986-.682 3.815-1.824 5.262l4.781 4.781-1.414 1.414-4.781-4.781c-1.447 1.142-3.276 1.824-5.262 1.824-4.694 0-8.5-3.806-8.5-8.5z"></path></g>
            </svg>
            <input type="text" placeholder="Search" />
          </div>
        </div>

        <div class="premium-ad">
          <h2>Upgrade to Premium</h2>
          <p>Get verified and unlock exclusive features!</p>
          <a href="/premium" class="premium-button">Get AY Premium</a>
        </div>

        <div class="whats-happening">
          <h2>What's happening</h2>

          <div class="trending-items">
            {#each trends as trend, i(i)}
              <div class="trending-item">
                <div class="trending-category">{trend.category}</div>
                <div class="trending-title">{trend.title}</div>
                {#if trend.tweets}
                  <div class="trending-count">{trend.tweets} posts</div>
                {/if}
              </div>
            {/each}
          </div>

          <div class="show-more">Show more</div>
        </div>

        <div class="who-to-follow">
          <h2>Who to follow</h2>

          <div class="follow-suggestions">
            {#each topThreeUsers as user, i(i)}
              <div class="follow-suggestion">
                <div class="follow-avatar">
                  <img src={user.profile_picture_url} alt="User Avatar" class="avatar" />
                </div>
                <div class="follow-info">
                  <div class="follow-name">
                    {user.name}
                    {#if user.is_verified}
                      <VerifiedBadge size="small" />
                    {/if}
                  </div>
                  <div class="follow-handle">@{user.username}</div>
                </div>
                <button type="button" class="follow-button">Follow</button>
              </div>
            {/each}
          </div>

          <div class="show-more">Show more</div>
        </div>
        <ThemeToggle />
        <div class="footer">
          <div class="footer-links">
            <a href="#">Terms</a>
            <a href="#">Privacy</a>
            <a href="#">Cookies</a>
            <a href="#">About</a>
          </div>
          <div class="copyright">© 2025 AppName</div>
        </div>
      </div>
    </aside>
  {/if}
</div>

<style>
  .app-container {
    display: flex;
    width: 100%;
    height: 100vh;
    margin: 0 auto;
    max-width: 1300px;
    overflow: hidden;
    position: relative;
    background-color: var(--bg-primary);
    color: var(--text-primary);
  }

  .mobile-header {
    display: none;
    height: 53px;
    padding: 0 16px;
    justify-content: space-between;
    align-items: center;
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    z-index: 100;
    background-color: var(--bg-primary);
    backdrop-filter: blur(12px);
    border-bottom: 1px solid var(--border-color);
  }

  .nav-column {
    flex-basis: 275px;
    flex-shrink: 0;
    height: 100vh;
    position: sticky;
    top: 0;
    border-right: 1px solid var(--border-color);
  }

  .nav-content {
    height: 100%;
    display: flex;
    flex-direction: column;
    padding: 0 12px;
    position: fixed;
    width: 275px;
    overflow-y: auto;
  }


  .logo {
    width: 100px;
    height: 100px;
    border-radius: 50%;
  }

  .nav-menu {
    list-style: none;
    padding: 0;
    margin: 8px 0;
    overflow-y: hidden;
  }

  .nav-item {
    display: flex;
    align-items: center;
    padding: 12px;
    border-radius: 9999px;
    cursor: pointer;
    transition: background-color 0.2s;
    margin-bottom: 4px;
    color: var(--text-primary);
  }

  .nav-item:hover {
    background-color: var(--hover-bg);
  }

  .nav-icon {
    margin-right: 16px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .nav-icon svg {
    width: 24px;
    height: 24px;
    fill: currentColor;
  }

  .nav-item.active {
    font-weight: 700;
    color: var(--accent-color);
  }

  .post-button {
    background-color: var(--accent-color);
    color: white;
    border: none;
    border-radius: 9999px;
    font-size: 17px;
    font-weight: 700;
    padding: 16px 0;
    width: 90%;
    margin: 16px auto;
    cursor: pointer;
    transition: background-color 0.2s;
    display: flex;
    justify-content: center;
    align-items: center;
  }

  .post-button:hover {
    background-color: var(--accent-hover);
  }

  .btn-icon {
    display: none;
  }

  .user-profile {
    display: flex;
    align-items: center;
    padding: 12px;
    border-radius: 9999px;
    cursor: pointer;
    transition: background-color 0.2s;
    margin-top: auto;
    margin-bottom: 12px;
  }

  .user-profile:hover {
    background-color: var(--hover-bg);
  }

  .avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    margin-right: 12px;
    background-color: var(--accent-color);
    color: white;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: 700;
    overflow: hidden;
  }

  .avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .avatar.small {
    width: 32px;
    height: 32px;
    font-size: 14px;
  }

  .user-info {
    flex: 1;
    min-width: 0;
  }

  .user-name {
    font-weight: 700;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .user-handle {
    color: var(--text-secondary);
    font-size: 14px;
  }

  .menu-dots {
    margin-left: auto;
    color: var(--text-secondary);
  }

  .profile-menu-popup {
    position: absolute;
    bottom: 80px;
    left: 12px;
    width: 260px;
    background-color: var(--bg-primary);
    border-radius: 16px;
    box-shadow: 0 0 15px rgba(0, 0, 0, 0.2);
    z-index: 1000;
    overflow: hidden;
    font-size: 15px;
    border: 1px solid var(--border-color);
  }

  .menu-items {
    list-style: none;
    margin: 0;
    padding: 0;
  }

  .menu-item {
    padding: 16px;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .menu-item:hover {
    background-color: var(--hover-bg);
  }

  .menu-item button {
    background: none;
    border: none;
    color: inherit;
    font: inherit;
    padding: 0;
    cursor: pointer;
    text-align: left;
    width: 100%;
  }

  .logout {
    color: var(--error-color);
  }

  .mobile-bottom-nav {
    display: none;
    position: fixed;
    bottom: 0;
    left: 0;
    right: 0;
    height: 50px;
    background-color: var(--bg-primary);
    border-top: 1px solid var(--border-color);
    z-index: 100;
    justify-content: space-around;
    align-items: center;
  }

  .mobile-nav-item {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 100%;
    height: 100%;
  }

  .mobile-nav-item svg {
    width: 24px;
    height: 24px;
    fill: var(--text-primary);
  }

  .mobile-nav-item.active svg {
    fill: var(--accent-color);
  }

  .mobile-post-button {
    background-color: var(--accent-color);
    border-radius: 50%;
    width: 40px;
    height: 40px;
    position: relative;
    top: -20px;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.2);
  }

  .mobile-post-button svg {
    fill: white;
  }

  .content-column {
    flex: 1;
    min-width: 0;
    height: 100vh;
    overflow-y: auto;
    border-left: 1px solid var(--border-color);
    border-right: 1px solid var(--border-color);
  }

  .sidebar-column {
    flex-basis: 350px;
    flex-shrink: 0;
    height: 100vh;
    position: sticky;
    top: 0;
  }

  .sidebar-content {
    height: 100%;
    display: flex;
    flex-direction: column;
    padding: 0 24px;
    position: fixed;
    width: 350px;
    overflow-y: auto;
  }

  .search-container {
    position: sticky;
    top: 0;
    padding: 12px 0;
    background-color: var(--bg-primary);
    z-index: 10;
  }

  .search-input {
    display: flex;
    align-items: center;
    background-color: var(--bg-secondary);
    border-radius: 9999px;
    padding: 12px 16px;
    transition: all 0.2s;
    border: 1px solid transparent;
  }

  .search-input:focus-within {
    background-color: var(--bg-primary);
    border-color: var(--accent-color);
  }

  .search-icon {
    width: 18px;
    height: 18px;
    fill: var(--text-secondary);
    margin-right: 12px;
  }

  .search-input input {
    background: transparent;
    border: none;
    outline: none;
    width: 100%;
    font-size: 15px;
    color: var(--text-primary);
  }

  .search-input input::placeholder {
    color: var(--text-secondary);
  }
  .whats-happening,
  .who-to-follow {
    background-color: var(--bg-secondary);
    border-radius: 16px;
    padding: 16px;
    margin-bottom: 16px;
  }

  .premium-ad {
    background: linear-gradient(135deg, var(--accent-color) 0%, var(--bg-secondary) 100%);
    border-radius: 16px;
    padding: 20px;
    color: white;
    margin-bottom: 16px;
  }

  .premium-ad h2 {
    font-size: 20px;
    font-weight: 800;
    margin-bottom: 8px;
    color: white;
  }

  .premium-ad p {
    font-size: 15px;
    margin-bottom: 16px;
    color: rgba(255, 255, 255, 0.9);
  }

  .premium-button {
    display: inline-block;
    background-color: var(--bg-secondary);
    color: var(--accent-color-dark);
    font-weight: 700;
    padding: 10px 16px;
    border-radius: 30px;
    text-decoration: none;
    font-size: 15px;
    text-align: center;
    transition: background-color 0.2s;
  }

  .premium-button:hover {
    background-color: var(--bg-primary);
  }

  h2 {
    font-size: 20px;
    font-weight: 800;
    margin: 0 0 16px 0;
  }

  .trending-items,
  .follow-suggestions {
    display: flex;
    flex-direction: column;
  }

  .trending-item {
    padding: 12px 0;
    border-bottom: 1px solid var(--border-color);
    cursor: pointer;
  }

  .trending-item:last-child {
    border-bottom: none;
  }

  .trending-item:hover {
    background-color: var(--hover-bg);
  }

  .trending-category {
    font-size: 13px;
    color: var(--text-secondary);
    margin-bottom: 4px;
  }

  .trending-title {
    font-weight: 700;
    font-size: 15px;
    margin-bottom: 4px;
  }

  .trending-count {
    font-size: 13px;
    color: var(--text-secondary);
  }

  .show-more {
    color: var(--accent-color);
    font-size: 15px;
    padding: 12px 0 0 0;
    cursor: pointer;
  }

  .follow-suggestion {
    display: flex;
    align-items: center;
    padding: 12px 0;
    border-bottom: 1px solid var(--border-color);
  }

  .follow-suggestion:last-child {
    border-bottom: none;
  }

  .follow-avatar {
    margin-right: 12px;
  }

  .follow-info {
    flex: 1;
    min-width: 0;
  }

  .follow-name {
    font-weight: 700;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    display: flex;
    align-items: center;
    gap: 4px;
  }

  .verified-badge {
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }

  .follow-handle {
    color: var(--text-secondary);
    font-size: 14px;
  }

  .follow-button {
    background-color: var(--accent-color);
    color: var(--bg-primary);
    border: none;
    border-radius: 9999px;
    font-size: 14px;
    font-weight: 700;
    padding: 8px 16px;
    margin-left: 12px;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .follow-button:hover {
    background-color: var(--text-secondary);
  }

  .footer {
    padding: 16px 0;
    color: var(--text-secondary);
    font-size: 13px;
  }

  .footer-links {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-bottom: 8px;
  }

  .footer-links a {
    color: var(--text-secondary);
    text-decoration: none;
  }

  .footer-links a:hover {
    text-decoration: underline;
  }

  .copyright {
    margin-top: 4px;
  }

  .modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    background: rgba(0, 0, 0, 0.5);
    backdrop-filter: blur(5px);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
    overflow: hidden;
  }

  .thread-composer-menu-popup {
    position: relative;
    width: 600px;
    background-color: var(--bg-primary);
    border-radius: 16px;
    box-shadow: 0 0 15px rgba(0, 0, 0, 0.2);
    z-index: 1001;
    overflow: hidden;
    font-size: 15px;
    border: 1px solid var(--border-color);
  }

  @media (max-width: 1200px) {
    .sidebar-column {
      flex-basis: 290px;
    }

    .sidebar-content {
      width: 290px;
    }
  }

  @media (max-width: 1020px) {
    .sidebar-column {
      display: none;
    }

    .nav-column {
      flex-basis: 88px;
      width: 88px;
    }

    .nav-content {
      width: 88px;
      align-items: center;
    }

    .nav-item span {
      display: none;
    }

    .nav-icon {
      margin-right: 0;
    }

    .btn-text {
      display: none;
    }

    .btn-icon {
      display: block;
      font-size: 24px;
    }

    .post-button {
      width: 50px;
      height: 50px;
      border-radius: 50%;
      padding: 0;
      display: flex;
      align-items: center;
      justify-content: center;
    }

    .user-info {
      display: none;
    }

    .menu-dots {
      display: none;
    }

    .thread-composer-menu-popup {
      width: 90%;
      max-width: 600px;
    }
  }

  @media (max-width: 688px) {
    .app-container {
      padding-top: 53px;
      padding-bottom: 50px;
    }

    .mobile-header {
      display: flex;
    }

    .nav-column {
      display: none;
    }

    .nav-column.mobile-nav-open {
      display: block;
      position: fixed;
      top: 53px;
      left: 0;
      width: 80%;
      max-width: 280px;
      height: calc(100vh - 53px);
      background-color: var(--bg-primary);
      z-index: 99;
      border-right: 1px solid var(--border-color);
      animation: slideIn 0.3s ease-out;
    }

    .nav-content {
      position: relative;
      width: 100%;
      height: calc(100vh - 53px);
    }

    .nav-item span {
      display: inline;
    }

    .mobile-bottom-nav {
      display: flex;
    }

    .content-column {
      margin-bottom: 50px;
    }

    @keyframes slideIn {
      from {
        transform: translateX(-100%);
      }
      to {
        transform: translateX(0);
      }
    }
  }
</style>
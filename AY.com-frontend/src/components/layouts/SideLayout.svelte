<script lang="ts">
  import { onMount } from "svelte";
  import type { User } from "../../lib/interface/interfaces";
  import { auth } from "../../lib/api/auth";
  import { link } from "svelte-routing";
  import ThreadComposer from "../thread/ThreadComposer.svelte";
  import ThemeToggle from "../ThemeToggle.svelte";
  import { userAPI } from "../../lib/api/user";
  import VerifiedBadge from "../VerifiedBadge.svelte";
  import Avatar from "../Avatar.svelte";
  import Icon, { type IconName } from "../Icon.svelte";
  import Logo from "../Logo.svelte";
  import { dialog } from "../../lib/actions/dialog";

  export let user: User;
  export let currentPath: string = "/";
  export let rightSideActive: boolean = true;

  let showProfileMenu = false;
  let showThreadComposer = false;
  let showMobileNav = false;
  let topThreeUsers : User[];

  type Destination = { path: string; label: string; icon: IconName };
  const destinations: Destination[] = [
    { path: "/", label: "Home", icon: "home" },
    { path: "/explore", label: "Explore", icon: "search" },
    { path: "/notifications", label: "Notifications", icon: "bell" },
    { path: "/messages", label: "Messages", icon: "message" },
    { path: "/bookmarks", label: "Bookmarks", icon: "bookmark" },
    { path: "/communities", label: "Communities", icon: "community" },
    { path: "/profile", label: "Profile", icon: "person" },
  ];
  $: navItems = user?.is_admin ? [...destinations, { path: "/admin", label: "Admin", icon: "shield" } as Destination] : destinations;

  const isCurrent = (path: string, current: string) =>
    current === path || (path === "/communities" && current.startsWith("/communities/"));

  const handleClickOutside = (event : MouseEvent) => {
    if (!(event.target instanceof Element)) return;

    if (showProfileMenu && !event.target.closest(".profile-menu, .menu-opener")) {
      showProfileMenu = false;
    }

    if (showMobileNav && !event.target.closest(".rail, .nav-opener")) {
      showMobileNav = false;
    }
  };

  const handleEscape = (event: KeyboardEvent) => {
    if (event.key === "Escape") {
      showProfileMenu = false;
      showMobileNav = false;
    }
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
    if (rightSideActive) loadTopThreeUsersByFollowers();
    document.addEventListener("click", handleClickOutside);

    currentPath = window.location.pathname;
    return () => {
      document.removeEventListener("click", handleClickOutside);
    };
  });
</script>

<svelte:window on:keydown={handleEscape} />

<div class="app-container">
  <a class="skip" href="#content">Skip to content</a>

  <header class="mobile-header">
    <button type="button" class="nav-opener rail-btn" aria-expanded={showMobileNav} aria-controls="main-nav" on:click={() => showMobileNav = !showMobileNav}>
      <Icon name={showMobileNav ? "close" : "menu"} />
      <span class="sr-only">Menu</span>
    </button>
    <a class="brand" href="/" use:link><Logo height={28} /></a>
    <button type="button" class="menu-opener rail-btn" aria-label="Account menu" aria-expanded={showProfileMenu} on:click={() => showProfileMenu = !showProfileMenu}>
      <Avatar src={user?.profile_picture_url} name={user?.name} size={32} />
    </button>
  </header>

  <nav class="rail" class:open={showMobileNav} id="main-nav" aria-label="Main">
    <a class="brand" href="/" use:link><Logo height={38} /></a>

    <ul>
      {#each navItems as item (item.path)}
        <li>
          <a
            href={item.path}
            use:link
            class="nav-item"
            aria-current={isCurrent(item.path, currentPath) ? "page" : undefined}
            title={item.label}
            on:click={() => showMobileNav = false}
          >
            <span class="nav-icon"><Icon name={item.icon} /></span>
            <span class="nav-label">{item.label}</span>
          </a>
        </li>
      {/each}
    </ul>

    <button class="btn primary post" type="button" title="New post" on:click={() => {showThreadComposer = true; showMobileNav = false;}}>
      <Icon name="plus" size={20} /><span class="nav-label">New post</span>
    </button>

    <button type="button" class="menu-opener account" aria-expanded={showProfileMenu} on:click={() => showProfileMenu = !showProfileMenu}>
      <Avatar src={user?.profile_picture_url} name={user?.name} size={40} />
      <span class="account-text">
        <span class="user-name">{user?.name}</span>
        <span class="user-handle">@{user?.username}</span>
      </span>
    </button>
  </nav>

  {#if showProfileMenu}
    <div class="profile-menu">
      <a href="/settings" use:link><Icon name="settings" size={18} /> Settings</a>
      <button type="button" on:click={() => auth.logout()}><Icon name="logout" size={18} /> Log out @{user?.username}</button>
    </div>
  {/if}

  <nav class="bottom-nav" aria-label="Quick">
    {#each [destinations[0], destinations[1]] as item (item.path)}
      <a href={item.path} use:link aria-current={isCurrent(item.path, currentPath) ? "page" : undefined}><Icon name={item.icon} /><span>{item.label}</span></a>
    {/each}
    <button type="button" class="bottom-post" on:click={() => showThreadComposer = true}><span class="plate"><Icon name="plus" /></span><span class="sr-only">New post</span></button>
    {#each [destinations[4], destinations[6]] as item (item.path)}
      <a href={item.path} use:link aria-current={isCurrent(item.path, currentPath) ? "page" : undefined}><Icon name={item.icon} /><span>{item.label}</span></a>
    {/each}
  </nav>

  {#if showThreadComposer}
    <div class="overlay">
      <div class="composer-dialog" aria-label="New post" use:dialog={() => showThreadComposer = false}>
        <div class="dialog-head">
          <h2>New post</h2>
          <button type="button" class="icon-btn" aria-label="Close new post" on:click={() => showThreadComposer = false}><Icon name="close" /></button>
        </div>
        <ThreadComposer {user} />
      </div>
    </div>
  {/if}

  <div class="content-column" class:full={!rightSideActive} id="content" tabindex="-1">
    <div class="content">
      <slot />
    </div>

    {#if rightSideActive}
      <aside aria-label="Suggestions">
        {#if topThreeUsers && currentPath !== "/explore"}
          <section>
            <h2>Most followed</h2>
            <ul class="people">
              {#each topThreeUsers as suggestion, i (i)}
                <li>
                  <a class="person" href="/profile/{suggestion.user_id}" use:link>
                    <Avatar src={suggestion.profile_picture_url} name={suggestion.name} size={40} />
                    <span class="person-text">
                      <span class="person-name">{suggestion.name} {#if suggestion.is_verified}<VerifiedBadge size="small" />{/if}</span>
                      <span class="person-sub">{suggestion.follower_count || 0} followers</span>
                    </span>
                  </a>
                </li>
              {/each}
            </ul>
          </section>
        {/if}

        <section>
          <h2>Premium</h2>
          <p>Ask for the verified mark next to your name. An admin reads every request.</p>
          <a href="/premium" use:link class="btn small">Apply for Premium</a>
        </section>

        <section class="foot">
          <ThemeToggle />
          <span>AY.com</span>
        </section>
      </aside>
    {/if}
  </div>
</div>

<style>
  .app-container {
    display: flex;
    height: 100dvh;
    overflow: hidden;
  }

  .skip {
    position: fixed;
    top: -60px;
    left: var(--s3);
    z-index: 1100;
    padding: var(--s2) var(--s4);
    border-radius: var(--r2);
    background: var(--accent-color);
    color: var(--on-accent);
    font-weight: 600;
  }

  .skip:focus {
    top: var(--s3);
  }

  /* The rail stays black in both themes: it is the ground of the monogram. */
  .rail {
    display: flex;
    flex: none;
    flex-direction: column;
    width: 244px;
    padding: var(--s5) var(--s4) var(--s4);
    border-right: 1px solid var(--rail-line);
    background: var(--rail);
    color: var(--rail-text);
    overflow-y: auto;
  }

  .rail :focus-visible,
  .mobile-header :focus-visible,
  .bottom-nav :focus-visible {
    outline-color: var(--rail-accent);
  }

  .brand {
    display: inline-flex;
    align-self: flex-start;
    margin: 0 0 var(--s5) var(--s2);
    color: var(--rail-text);
  }

  .rail ul {
    display: grid;
    gap: 2px;
  }

  .nav-item {
    display: flex;
    align-items: center;
    gap: var(--s3);
    min-height: 46px;
    padding-right: var(--s3);
    border-radius: var(--r2);
    color: var(--rail-muted);
    font-weight: 600;
    text-decoration: none;
  }

  .nav-item:hover {
    background: var(--rail-hover);
    color: var(--rail-text);
  }

  .nav-item:active {
    color: var(--rail-accent);
  }

  .nav-icon {
    position: relative;
    display: grid;
    place-items: center;
    width: 46px;
    height: 34px;
  }

  .nav-item[aria-current] {
    color: var(--rail-text);
  }

  /* The current page is marked by a stroke of the monogram behind its icon, which stays when the labels go. */
  .nav-item[aria-current] .nav-icon {
    background: var(--rail-accent);
    color: var(--rail);
    clip-path: polygon(14px 0, 100% 0, calc(100% - 14px) 100%, 0 100%);
  }

  .post {
    width: 100%;
    margin: var(--s5) 0;
    color: var(--rail);
  }

  .post:hover:not(:disabled) {
    color: var(--rail);
  }

  .post::before {
    background: var(--rail-text);
  }

  .post:hover:not(:disabled)::before {
    background: var(--rail-accent);
  }

  .account {
    display: flex;
    align-items: center;
    gap: var(--s3);
    margin-top: auto;
    padding: var(--s2);
    border-radius: var(--r2);
  }

  .account:hover,
  .rail-btn:hover {
    background: var(--rail-hover);
  }

  .account:active,
  .rail-btn:active {
    background: var(--rail-line);
  }

  .account-text {
    display: grid;
    min-width: 0;
  }

  .user-name,
  .user-handle {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .user-name {
    font-weight: 700;
    line-height: 1.3;
  }

  .user-handle {
    color: var(--rail-muted);
    font-size: var(--t-sm);
  }

  .profile-menu {
    position: fixed;
    bottom: 78px;
    left: var(--s4);
    z-index: 200;
    min-width: 212px;
    padding: 6px;
    border: 1px solid var(--border-color);
    border-radius: var(--r2);
    background: var(--bg-primary);
    box-shadow: var(--shadow-lift);
  }

  .profile-menu a,
  .profile-menu button {
    display: flex;
    align-items: center;
    gap: var(--s3);
    width: 100%;
    min-height: 44px;
    padding: 0 var(--s3);
    border-radius: var(--r1);
    color: var(--text-primary);
    font-weight: 600;
    font-size: 0.9375rem;
    text-decoration: none;
  }

  .profile-menu a:hover,
  .profile-menu button:hover {
    background: var(--hover-bg);
  }

  .profile-menu a:active,
  .profile-menu button:active {
    background: var(--border-color);
  }

  .mobile-header,
  .bottom-nav {
    display: none;
  }

  .composer-dialog {
    width: 100%;
    max-width: 620px;
    border-radius: var(--r3);
    background: var(--bg-primary);
    box-shadow: var(--shadow-lift);
  }

  .composer-dialog .dialog-head {
    border-radius: var(--r3) var(--r3) 0 0;
  }

  .composer-dialog :global(.composer-container) {
    margin: 0;
    border: 0;
  }

  /* One scroll area for the page and the side column, so the wheel works over the whole width. */
  .content-column {
    display: grid;
    flex: 1;
    grid-template-columns: minmax(0, 660px) 272px;
    justify-content: center;
    gap: var(--s6);
    min-width: 0;
    padding: 0 var(--s6);
    overflow-y: auto;
  }

  .content-column:focus {
    outline: none;
  }

  .content {
    min-width: 0;
    padding-bottom: var(--s6);
  }

  .content-column.full {
    grid-template-rows: 100%;
    grid-template-columns: minmax(0, 1180px);
  }

  .full .content {
    padding-bottom: 0;
  }

  aside {
    position: sticky;
    top: 0;
    display: grid;
    align-content: start;
    gap: var(--s6);
    height: fit-content;
    padding: 33px 0 var(--s6);
  }

  aside h2 {
    margin-bottom: var(--s3);
    font-size: var(--t-md);
  }

  aside p {
    margin-bottom: var(--s3);
    color: var(--text-secondary);
    font-size: var(--t-sm);
  }

  .people {
    display: grid;
    gap: var(--s1);
  }

  .people .person {
    padding: 6px 0;
  }

  .foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding-top: var(--s4);
    border-top: 1px solid var(--border-color);
    color: var(--text-secondary);
    font-size: var(--t-sm);
  }

  @media (max-width: 1180px) {
    aside {
      display: none;
    }

    .content-column {
      grid-template-columns: minmax(0, 700px);
    }
  }

  @media (max-width: 1020px) and (min-width: 701px) {
    .rail {
      align-items: center;
      width: 78px;
      padding-inline: 0;
    }

    .brand {
      align-self: center;
      margin-left: 0;
    }

    .nav-item {
      padding: 0;
    }

    .nav-label,
    .account-text {
      position: absolute;
      width: 1px;
      height: 1px;
      overflow: hidden;
      clip-path: inset(50%);
      white-space: nowrap;
    }

    .post {
      width: 60px;
      padding: 0 14px 0 0;
    }

    .content-column {
      padding: 0 var(--s5);
    }
  }

  @media (max-width: 700px) {
    .app-container {
      display: grid;
      grid-template-columns: minmax(0, 1fr);
      grid-template-rows: auto minmax(0, 1fr) auto;
    }

    .mobile-header {
      grid-row: 1;
      z-index: 120;
      display: flex;
      align-items: center;
      justify-content: space-between;
      height: 54px;
      padding: 0 var(--s2);
      background: var(--rail);
      color: var(--rail-text);
    }

    .mobile-header .brand {
      display: grid;
      align-self: center;
      place-items: center;
      width: 52px;
      height: 44px;
      margin: 0;
    }

    .rail-btn {
      display: grid;
      place-items: center;
      width: 44px;
      height: 44px;
      border-radius: var(--r2);
    }

    .rail {
      position: fixed;
      inset: 54px auto 0 0;
      z-index: 119;
      display: none;
      width: min(280px, 84vw);
      padding-top: var(--s4);
    }

    .rail.open {
      display: flex;
    }

    .rail .brand {
      display: none;
    }

    .profile-menu {
      top: 58px;
      right: var(--s2);
      bottom: auto;
      left: auto;
    }

    .content-column,
    .content-column.full {
      grid-row: 2;
      grid-template-columns: minmax(0, 1fr);
      padding: 0 var(--s3);
    }

    .bottom-nav {
      display: grid;
      grid-row: 3;
      grid-template-columns: repeat(5, minmax(0, 1fr));
      height: calc(58px + env(safe-area-inset-bottom));
      padding-bottom: env(safe-area-inset-bottom);
      background: var(--rail);
    }

    .bottom-nav a,
    .bottom-nav button {
      display: grid;
      align-content: center;
      justify-items: center;
      gap: 2px;
      color: var(--rail-muted);
      font-weight: 600;
      font-size: 0.6875rem;
      text-decoration: none;
    }

    .bottom-nav a:hover,
    .bottom-nav a[aria-current] {
      color: var(--rail-text);
    }

    .bottom-nav a:active {
      color: var(--rail-accent);
    }

    .bottom-nav a[aria-current] :global(svg) {
      color: var(--rail-accent);
    }

    .bottom-nav a:focus-visible,
    .bottom-nav button:focus-visible {
      outline-offset: -4px;
    }

    .plate {
      display: grid;
      place-items: center;
      width: 60px;
      height: 38px;
      background: var(--rail-text);
      color: var(--rail);
      clip-path: polygon(19px 0, 100% 0, calc(100% - 19px) 100%, 0 100%);
    }

    .bottom-post:hover .plate,
    .bottom-post:active .plate {
      background: var(--rail-accent);
    }
  }

  @media (max-width: 700px) and (prefers-reduced-motion: no-preference) {
    .rail.open {
      animation: rail-in 160ms ease-out;
    }

    @keyframes rail-in {
      from {
        transform: translateX(-24px);
        opacity: 0;
      }
    }
  }
</style>

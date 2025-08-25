<script lang="ts">
  import { Router, Route } from "svelte-routing";
  import { onMount } from "svelte";
  import Login from "./pages/Login.svelte";
  import Register from "./pages/Register.svelte";
  import HomePage from "./pages/HomePage.svelte";
  import ProfilePage from "./pages/ProfilePage.svelte";
  import ProtectedRoute from "./components/routes/ProtectedRoute.svelte";
  import BookmarksPage from "./pages/BookmarksPage.svelte";
  import ThreadRepliesPage from "./pages/ThreadRepliesPage.svelte";
  import NotificationPage from "./pages/NotificationPage.svelte";
  import OtherProfilePage from "./pages/OtherProfilePage.svelte";
  import MessagesPage from "./pages/MessagesPage.svelte";
  import CommunitiesPage from "./pages/CommunitiesPage.svelte";
  import CommunityDetailPage from "./pages/CommunityDetailPage.svelte";
  import CreateCommunityPage from "./pages/CreateCommunityPage.svelte";
  import SettingsPage from "./pages/SettingsPage.svelte";
  import AdminProtectedRoute from "./components/routes/AdminProtectedRoute.svelte";
  import AdminPage from "./pages/AdminPage.svelte";
  import LandingPage from "./pages/LandingPage.svelte";  import { fontSize, fontColor, initializeTheme, initializeFontSettings } from "./lib/store/themeStore";
  import type { FontSize, FontColor } from "./lib/store/themeStore";
    import PremiumPage from "./pages/PremiumPage.svelte";
    import ExplorePage from "./pages/ExplorePage.svelte";
    import ForgotPasswordPage from "./pages/ForgotPasswordPage.svelte";

  let currentFontSize: FontSize = "medium";
  let currentFontColor: FontColor = "default";

  fontSize.subscribe(size => {
    currentFontSize = size;
    updateBodyClasses();
  });

  fontColor.subscribe(color => {
    currentFontColor = color;
    updateBodyClasses();
  });
  onMount(() => {
    initializeTheme();
    initializeFontSettings();
    updateBodyClasses();
  });

  function updateBodyClasses() {
    document.body.classList.remove("font-size-small", "font-size-medium", "font-size-large");
    document.body.classList.add(`font-size-${currentFontSize}`);

    document.body.classList.remove(
      "font-color-default",
      "font-color-blue",
      "font-color-yellow",
      "font-color-green",
      "font-color-purple"
    );
    document.body.classList.add(`font-color-${currentFontColor}`);
  }
</script>

  <Router>
    <Route path="/landing"><LandingPage /></Route>
    <Route path="/login"><Login /></Route>
    <Route path="/forgot"><ForgotPasswordPage /></Route>
    <Route path="/register"><Register /></Route>

    <Route path="/"><ProtectedRoute component={HomePage} /></Route>
    <Route path="/profile"><ProtectedRoute component={ProfilePage} /></Route>
    <Route path="/profile/:id" let:params>
      <ProtectedRoute component={OtherProfilePage} params={{id: params.id}} />
    </Route>

    <Route path="/threadReplies/:id" let:params>
      <ProtectedRoute component={ThreadRepliesPage} params={{id: params.id}} />
    </Route>

    <Route path="/bookmarks"><ProtectedRoute component={BookmarksPage} /></Route>
    <Route path="/explore"><ProtectedRoute component={ExplorePage} /></Route>
    <Route path="/notifications"><ProtectedRoute component={NotificationPage} /></Route>
    <Route path="/messages"><ProtectedRoute component={MessagesPage} /></Route>
    <Route path="/settings"><ProtectedRoute component={SettingsPage} /></Route>
    <Route path="/communities"><ProtectedRoute component={CommunitiesPage} /></Route>
    <Route path="/communities/:id" let:params>
      <ProtectedRoute component={CommunityDetailPage} params={{id: params.id}} />
    </Route>
    <Route path="/createCommunity"><ProtectedRoute component={CreateCommunityPage} /></Route>
    <Route path="/premium"><ProtectedRoute component={PremiumPage} /></Route>

    <Route path="/admin">
      <AdminProtectedRoute component={AdminPage} />
    </Route>
  </Router>

<style>
  .app {
    height: 100%;
    min-height: 100vh;
  }

  :global(.font-size-small) { --app-font-size: var(--font-size-small); }
  :global(.font-size-medium) { --app-font-size: var(--font-size-medium); }
  :global(.font-size-large) { --app-font-size: var(--font-size-large); }

  :global(.font-color-default) { --app-font-color: var(--text-primary); }
  :global(.font-color-blue) { --app-font-color: var(--blue-color); }
  :global(.font-color-green) { --app-font-color: var(--green-color); }
  :global(.font-color-yellow) { --app-font-color: var(--yellow-color); }
  :global(.font-color-purple) { --app-font-color: var(--purple-color); }
</style>
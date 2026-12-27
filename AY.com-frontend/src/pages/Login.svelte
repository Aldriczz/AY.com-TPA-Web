<script lang="ts">  import { auth } from "../lib/api/auth";
  import Alert from "../components/Alert.svelte";
  import Input from "../components/Input.svelte";
  import Button from "../components/Button.svelte";
  import AuthShell from "../components/layouts/AuthShell.svelte";
  import { onMount } from "svelte";
  import { get } from "svelte/store";
  import { theme } from "../lib/store/themeStore";
  import { link, navigate } from "svelte-routing";

  let email = "";
  let password = "";
  let message = "";
  let isLoading = false;
  let isSuccess = false;

  let recaptchaToken = "";
  let recaptchaInstance: number;
  const GOOGLE_CLIENT_ID = import.meta.env.VITE_GOOGLE_CLIENT_ID || "";
  let googleAuthInitialized = false;

  onMount(() => {
    if(auth.isAuthenticated()) {
      navigate("/");
    }


    const recaptchaScript = document.createElement("script");
    recaptchaScript.src = "https://www.google.com/recaptcha/api.js?onload=onRecaptchaLoaded&render=explicit";
    recaptchaScript.async = true;
    recaptchaScript.defer = true;

    window.onRecaptchaLoaded = renderRecaptcha;

    document.head.appendChild(recaptchaScript);

    const googleScript = document.createElement("script");
    googleScript.src = "https://accounts.google.com/gsi/client";
    googleScript.async = true;
    googleScript.defer = true;
    googleScript.onload = initializeGoogleAuth;

    document.head.appendChild(googleScript);

    return () => {
      if (document.head.contains(recaptchaScript)) {
        document.head.removeChild(recaptchaScript);
      }
      if (document.head.contains(googleScript)) {
        document.head.removeChild(googleScript);
      }
      delete window.onRecaptchaLoaded;
    };
  });

  function initializeGoogleAuth() {
    if (!window.google || googleAuthInitialized) return;

    googleAuthInitialized = true;    window.google.accounts.id.initialize({
      client_id: GOOGLE_CLIENT_ID,
      callback: handleGoogleLogin,
      auto_select: false,
      cancel_on_tap_outside: true,      ux_mode: "popup",
      context: "signin",
      origin: window.location.origin,
    });

    const googleButtonContainer = document.getElementById("google-login-button");
    if (googleButtonContainer) {
      window.google.accounts.id.renderButton(googleButtonContainer, {
        theme: "outline",
        size: "large",
        shape: "rectangular",
        width: "100%",
        text: "signin_with",
        logo_alignment: "center",
      });
    }
  }

  async function handleGoogleLogin(response: { credential: string }) {
    isLoading = true;
    message = "";
    isSuccess = false;

    try {
      const tokenId = response.credential;

      const authResponse = await auth.loginWithGoogle(tokenId, "");

      if (authResponse.success) {
        isSuccess = true;
        navigate("/");
      } else {
        message = authResponse.message || "Failed to login with Google";
      }
    } catch (error: any) {
      message = error.message || "Google login failed";
    } finally {
      isLoading = false;
    }
  }

  function renderRecaptcha() {
    if (window.grecaptcha && document.getElementById("login-recaptcha")) {
      recaptchaInstance = window.grecaptcha.render("login-recaptcha", {
        "sitekey": "6LeIxAcTAAAAAJcZVRqyHh71UMIEGNQ_MXjiZKhI",
        "callback": onRecaptchaVerified,
        "theme": get(theme)
      });
    }
  }

  function onRecaptchaVerified(token: string) {
    recaptchaToken = token;
  }

  function resetRecaptcha() {
    if (window.grecaptcha && recaptchaInstance !== undefined) {
      window.grecaptcha.reset(recaptchaInstance);
      recaptchaToken = "";
    }
  }

  async function handleLogin() {
    if (!recaptchaToken) {
      message = "Please complete the reCAPTCHA verification";
      return;
    }

    isLoading = true;
    message = "";
    isSuccess = false;
    try {
      const response = await auth.login(email, password);
      if(response.success){
        isSuccess = true;
        navigate("/");
      }
      message = response.message;
    } catch (err: any) {
      message = err.message;
    } finally {
      isLoading = false;
      resetRecaptcha();
    }
  }
</script>

<AuthShell title="Sign in">
  <form on:submit|preventDefault={handleLogin}>
    {#if message && !isSuccess}
      <Alert type="error" {message} />
    {/if}

    <Input type="email" name="email" bind:value={email} label="Email address" required />
    <Input type="password" name="password" bind:value={password} label="Password" required />

    <div class="recaptcha"><div id="login-recaptcha"></div></div>

    <Button type="submit" disabled={isLoading} fullWidth={true} variant="primary">
      {isLoading ? "Signing in..." : "Sign in"}
    </Button>
    {#if GOOGLE_CLIENT_ID}
      <div id="google-login-button" class="google"></div>
    {/if}
  </form>

  <p class="other"><a href="/forgot" use:link>Forgot your password?</a></p>
  <p class="other">New here? <a href="/register" use:link>Create an account</a></p>
</AuthShell>

<style>
  /* Keeps the place of a widget that arrives later */
  .recaptcha {
    min-height: 78px;
    overflow: hidden;
  }

  .google {
    min-height: 44px;
  }

  .other a {
    display: inline-block;
    padding: 6px 0;
    font-weight: 600;
  }

  .other + .other {
    margin-top: -14px;
  }

  @media (max-width: 340px) {
    .recaptcha > div {
      transform: scale(0.94);
      transform-origin: 0 0;
    }
  }
</style>

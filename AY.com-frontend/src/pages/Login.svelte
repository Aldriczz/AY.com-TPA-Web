<script lang="ts">  import { auth } from "../lib/api/auth";
  import Alert from "../components/Alert.svelte";
  import Input from "../components/Input.svelte";
  import Button from "../components/Button.svelte";
  import "../styles/LoginPageStyles.css";
  import { onMount } from "svelte";
  import { navigate } from "svelte-routing";

  declare global {
    interface Window {
      grecaptcha: {
        ready: (callback: () => void) => void;
        render: (container: string | HTMLElement, parameters: any) => number;
        reset: (widgetId?: number) => void;
        execute: (widgetId?: number) => void;
      };
      onRecaptchaLoaded: () => void;
      google: {
        accounts: {
          id: {
            initialize: (config: any) => void;
            renderButton: (container: HTMLElement, options: any) => void;
            prompt: () => void;
          };
          oauth2: {
            initTokenClient: (config: any) => any;
          };
        };
      };
    }
  }
  let email = "";
  let password = "";
  let message = "";
  let isLoading = false;
  let isSuccess = false;
  let rememberMe = false;
  let isMounted = false;
  let recaptchaToken = "";
  let recaptchaInstance: number;
  const GOOGLE_CLIENT_ID = import.meta.env.VITE_GOOGLE_CLIENT_ID || "";
  let googleAuthInitialized = false;

  onMount(() => {
    if(auth.isAuthenticated()) {
      navigate("/");
    }

    setTimeout(() => {
      isMounted = true;
    }, 100);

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
        "theme": "light"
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

<div class="login-wrapper">
  <div class="login-container">
    <div class="login-card" class:mounted={isMounted}>
      <div class="login-header">
        <div class="brand-logo">AY.com</div>
        <h1 class="login-title">Welcome back</h1>
        <p class="login-subtitle">Sign in to your account</p>
      </div>

      <div class="login-body">
        <form on:submit|preventDefault={handleLogin}>
          {#if message && !isSuccess}
            <Alert type="error" {message} />
          {/if}
          {#if isSuccess}
            <Alert type="success" {message} />
          {/if}

          <div class="form-group">
            <Input
              type="email"
              name="email"
              bind:value={email}
              placeholder="Email address"
              label="Email address"
              required
            />
          </div>

          <div class="form-group">
            <Input
              type="password"
              name="password"
              bind:value={password}
              placeholder="Password"
              label="Password"
              required
            />
          </div>

          <div class="form-options">
            <div class="remember-me">
              <input type="checkbox" id="remember" bind:checked={rememberMe}>
              <label for="remember">Remember me</label>
            </div>
            <div class="forgot-password">
              <a href="/forgot">Forgot password?</a>
            </div>
          </div>

          <div class="recaptcha-container form-group">
            <div id="login-recaptcha"></div>
          </div>          <Button
            type="submit"
            disabled={isLoading}
            fullWidth={true}
            variant="primary"
          >
            {isLoading ? "Signing in..." : "Sign in"}
          </Button>

          <div class="separator">
            <span>OR</span>
          </div>

          <div id="google-login-button" class="google-login-button"></div>
        </form>
      </div>

      <div class="login-footer">
        <p>Don't have an account? <a href="/register">Create an account</a></p>
      </div>
    </div>
  </div>
</div>

<style>
  .login-wrapper {
    min-height: 100vh;
    width: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 20px;
    background: var(--bg-secondary, #f7f9fa);
    color: var(--text-primary);
  }

  .login-wrapper.dark {
    background: var(--bg-secondary, #16181c);
  }

  .login-container {
    width: 100%;
    max-width: 450px;
    margin: 0 auto;
  }

  .login-card {
    background-color: var(--bg-primary, #ffffff);
    border-radius: 16px;
    box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
    padding: 40px;
    opacity: 0;
    transform: translateY(20px);
    transition: opacity 0.5s ease, transform 0.5s ease;
  }

  .login-card.mounted {
    opacity: 1;
    transform: translateY(0);
  }

  .login-header {
    text-align: center;
    margin-bottom: 32px;
  }

  .brand-logo {
    font-size: 28px;
    font-weight: 700;
    color: var(--accent-color, #1da1f2);
    margin-bottom: 16px;
  }

  .login-title {
    font-size: 24px;
    font-weight: 700;
    margin: 0 0 8px;
    color: var(--text-primary);
  }

  .login-subtitle {
    color: var(--text-secondary, #536471);
    font-size: 16px;
    margin: 0;
  }

  .login-body {
    margin-bottom: 24px;
  }

  .form-group {
    margin-bottom: 20px;
  }

  .recaptcha-container {
    display: flex;
    justify-content: center;
  }

  .form-options {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 24px;
    flex-wrap: wrap;
    gap: 10px;
  }

  .remember-me {
    display: flex;
    align-items: center;
    font-size: 14px;
  }

  .remember-me input {
    margin-right: 8px;
    accent-color: var(--accent-color, #1da1f2);
  }

  .forgot-password a {
    color: var(--accent-color, #1da1f2);
    text-decoration: none;
    font-size: 14px;
  }

  .forgot-password a:hover {
    text-decoration: underline;
  }

  .login-footer {
    text-align: center;
    color: var(--text-secondary, #536471);
    font-size: 14px;
  }

  .login-footer a {
    color: var(--accent-color, #1da1f2);
    text-decoration: none;
    font-weight: 500;
  }
  .login-footer a:hover {
    text-decoration: underline;
  }

  .separator {
    display: flex;
    align-items: center;
    text-align: center;
    margin: 20px 0;
    color: var(--text-secondary);
  }

  .separator::before,
  .separator::after {
    content: '';
    flex: 1;
    border-bottom: 1px solid var(--border-color, #eff3f4);
  }

  .separator span {
    padding: 0 10px;
    font-size: 14px;
  }

  .google-login-button {
    width: 100%;
    margin-bottom: 20px;
    display: flex;
    justify-content: center;
  }

  /* Responsive adjustments */
  @media (max-width: 576px) {
    .login-wrapper {
      padding: 10px;
    }

    .login-card {
      padding: 30px 20px;
      border-radius: 12px;
    }

    .brand-logo {
      font-size: 24px;
    }

    .login-title {
      font-size: 20px;
    }

    .login-subtitle {
      font-size: 14px;
    }

    .form-options {
      flex-direction: column;
      align-items: flex-start;
      gap: 16px;
    }
  }
</style>
<script lang="ts">
  import { onMount } from "svelte";
  import Button from "../components/Button.svelte";
  import darkThemeLogo from "../assets/dark_theme_logo.jpg";
  import { auth } from "../lib/api/auth";
  import { navigate } from "svelte-routing";

  let isLoggedIn = false;

  onMount(async () => {
    isLoggedIn = await auth.isAuthenticated();
    if (isLoggedIn) {
      navigate("/");
    }
  });

  function goToLogin() {
    navigate("/login");
  }
</script>

<div class="landing-wrapper">
  <div class="landing-container">
    <div class="logo-section">
      <div class="logo">
        <img src={darkThemeLogo} alt="AY Logo" />
      </div>
    </div>
    <div class="content-section">
      <h1>Happening now</h1>
      <p class="tagline">Join today.</p>
      <p class="description">Connect, share, engage.</p>

      <div class="cta-buttons">
        <Button
          on:click={() => navigate("/register")}
          variant="primary"
          fullWidth={true}
        >
          Create account
        </Button>

        <div class="login-section">
          <p>Already have an account?</p>
          <button type="button" on:click={goToLogin} class="sign-in-link">Sign in</button>
        </div>
      </div>
    </div>
  </div>
</div>

<style>
  .landing-wrapper {
    width: 100%;
    min-height: 100vh;
    color: #ffffff;
    background-color: #000000;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .landing-container {
    width: 100%;
    max-width: 1200px;
    display: flex;
    flex-direction: row;
    min-height: 100vh;
    padding: 20px;
  }

  .logo-section {
    display: flex;
    align-items: center;
    justify-content: center;
    flex: 1;
  }

  .logo {
    display: flex;
    justify-content: center;
    align-items: center;
  }

  .logo img {
    max-width: 300px;
    height: auto;
  }

  .content-section {
    flex: 1;
    display: flex;
    flex-direction: column;
    justify-content: center;
    padding: 20px;
  }

  h1 {
    font-size: 64px;
    font-weight: 700;
    margin: 0 0 20px 0;
    line-height: 1.1;
    color: #ffffff;
  }

  .tagline {
    font-size: 32px;
    font-weight: 500;
    margin: 0 0 5px 0;
  }

  .description {
    font-size: 18px;
    color: rgba(255, 255, 255, 0.7);
    margin-bottom: 30px;
  }

  .cta-buttons {
    max-width: 380px;
  }

  .login-section {
    display: flex;
    gap: 8px;
    margin-top: 16px;
    align-items: center;
  }

  .login-section p {
    font-size: 14px;
    color: rgba(255, 255, 255, 0.7);
    margin: 0;
  }

  .sign-in-link {
    color: #1da1f2;
    text-decoration: none;
    font-weight: 500;
    font-size: 14px;
    background: none;
    border: none;
    padding: 0;
    margin: 0;
    cursor: pointer;
  }

  .sign-in-link:hover {
    text-decoration: underline;
  }

  /* Responsive Styles */
  @media (max-width: 992px) {
    .landing-container {
      flex-direction: column;
    }

    .logo-section {
      margin-top: 50px;
    }

    .content-section {
      text-align: center;
      align-items: center;
    }

    .login-section {
      justify-content: center;
    }
  }

  @media (max-width: 576px) {
    .logo img {
      max-width: 200px;
    }

    .logo {
      font-size: 80px;
    }

    h1 {
      font-size: 42px;
    }

    .tagline {
      font-size: 24px;
    }

    .content-section {
      padding: 10px;
    }
  }
</style>
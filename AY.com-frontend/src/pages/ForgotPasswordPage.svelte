<script lang="ts">
  import { onMount } from "svelte";
  import { navigate } from "svelte-routing";
  import Alert from "../components/Alert.svelte";
  import Input from "../components/Input.svelte";
  import Button from "../components/Button.svelte";
  import { auth } from "../lib/api/auth";

  let email = "";
  let securityAnswer = "";
  let newPassword = "";
  let confirmPassword = "";

  let message = "";
  let isLoading = false;
  let isSuccess = false;
  let isMounted = false;

  let step = 1;
  let securityQuestion = "";
  let userId = "";

  onMount(() => {
    if(auth.isAuthenticated()) {
      navigate("/");
    }

    setTimeout(() => {
      isMounted = true;
    }, 100);
  });
  async function handleGetSecurityQuestion() {
    if (!email) return;

    isLoading = true;
    message = "";
    isSuccess = false;

    try {
      const response = await auth.getSecurityQuestion(email);

      if (response.success) {
        isSuccess = true;
        securityQuestion = response.data.security_question;
        userId = response.data.user_id;
        step = 2;
        message = "Please answer your security question";
      } else {
        isSuccess = false;
        message = response.message || "Email not found";
      }
    } catch (err: Error | unknown) {
      isSuccess = false;
      message = err instanceof Error ? err.message : "Failed to retrieve security question";
    } finally {
      isLoading = false;
    }
  }
  async function handleVerifySecurityAnswer() {
    if (!securityAnswer) return;

    isLoading = true;
    message = "";
    isSuccess = false;

    try {
      const response = await auth.validateSecurityAnswer(userId, securityAnswer);

      if (response.success) {
        isSuccess = true;
        step = 3;
        message = "Security answer verified. Please set your new password";
      } else {
        isSuccess = false;
        message = response.message || "Incorrect answer";
      }
    } catch (err: Error | unknown) {
      isSuccess = false;
      message = err instanceof Error ? err.message : "Failed to verify security answer";
    } finally {
      isLoading = false;
    }
  }
    async function handleResetPassword() {
    if (!newPassword || !confirmPassword || newPassword !== confirmPassword) {
      message = "Passwords don't match";
      isSuccess = false;
      return;
    }

    isLoading = true;
    message = "";
    isSuccess = false;

    try {
      const response = await auth.resetPassword(userId, newPassword, confirmPassword);

      if (response.success) {
        isSuccess = true;
        message = "Password reset successfully. Redirecting to login...";

        setTimeout(() => {
          navigate("/login");
        }, 2000);
      } else {
        isSuccess = false;
        message = response.message || "Failed to reset password";
      }
    } catch (err: Error | unknown) {
      isSuccess = false;
      message = err instanceof Error ? err.message : "Failed to reset password";
    } finally {
      isLoading = false;
    }
  }
</script>

<div class="forgot-password-wrapper">
  <div class="forgot-password-container">
    <div class="forgot-password-card" class:mounted={isMounted}>      <div class="forgot-password-header">
        <div class="brand-logo">AY.com</div>
        <h1 class="forgot-password-title">Forgot Password?</h1>
        <p class="forgot-password-subtitle">
          {#if step === 1}
            Enter your email address to get your security question
          {:else if step === 2}
            Answer your security question to reset your password
          {:else}
            Enter your new password
          {/if}
        </p>
      </div>

      <div class="forgot-password-body">
        {#if message}
          <Alert type={isSuccess ? "success" : "error"} {message} />
        {/if}

        {#if step === 1}
          <form on:submit|preventDefault={handleGetSecurityQuestion}>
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

            <Button
              type="submit"
              disabled={isLoading || !email}
              fullWidth={true}
              variant="primary"
            >
              {isLoading ? "Processing..." : "Get Security Question"}
            </Button>
          </form>
        {:else if step === 2}
          <form on:submit|preventDefault={handleVerifySecurityAnswer}>
            <div class="form-group security-question">
              <p class="question-text">{securityQuestion}</p>
            </div>
            <div class="form-group">
              <Input
                type="text"
                name="securityAnswer"
                bind:value={securityAnswer}
                placeholder="Your answer"
                label="Security Answer"
                required
              />
            </div>

            <Button
              type="submit"
              disabled={isLoading || !securityAnswer}
              fullWidth={true}
              variant="primary"
            >
              {isLoading ? "Verifying..." : "Verify Answer"}
            </Button>
          </form>
        {:else if step === 3}
          <form on:submit|preventDefault={handleResetPassword}>
            <div class="form-group">
              <Input
                type="password"
                name="newPassword"
                bind:value={newPassword}
                placeholder="New password"
                label="New Password"
                required
              />
            </div>
            <div class="form-group">
              <Input
                type="password"
                name="confirmPassword"
                bind:value={confirmPassword}
                placeholder="Confirm new password"
                label="Confirm Password"
                required
              />
            </div>

            <Button
              type="submit"
              disabled={isLoading || !newPassword || !confirmPassword}
              fullWidth={true}
              variant="primary"
            >
              {isLoading ? "Resetting..." : "Reset Password"}
            </Button>
          </form>
        {/if}
      </div>

      <div class="forgot-password-footer">
        <p>Remember your password? <a href="/login">Sign in</a></p>
      </div>
    </div>
  </div>
</div>

<style>
  .forgot-password-wrapper {
    min-height: 100vh;
    width: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 20px;
    background: var(--bg-secondary, #f7f9fa);
    color: var(--text-primary);
  }

  .forgot-password-wrapper.dark {
    background: var(--bg-secondary, #16181c);
  }

  .forgot-password-container {
    width: 100%;
    max-width: 450px;
    margin: 0 auto;
  }

  .forgot-password-card {
    background-color: var(--bg-primary, #ffffff);
    border-radius: 16px;
    box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
    padding: 40px;
    opacity: 0;
    transform: translateY(20px);
    transition: opacity 0.5s ease, transform 0.5s ease;
  }

  .forgot-password-card.mounted {
    opacity: 1;
    transform: translateY(0);
  }

  .forgot-password-header {
    text-align: center;
    margin-bottom: 32px;
  }

  .brand-logo {
    font-size: 28px;
    font-weight: 700;
    color: var(--accent-color, #1da1f2);
    margin-bottom: 16px;
  }

  .forgot-password-title {
    font-size: 24px;
    font-weight: 700;
    margin: 0 0 8px;
    color: var(--text-primary);
  }

  .forgot-password-subtitle {
    color: var(--text-secondary, #536471);
    font-size: 16px;
    margin: 0;
    padding: 0 10px;
  }

  .forgot-password-body {
    margin-bottom: 24px;
  }
  .form-group {
    margin-bottom: 24px;
  }

  .security-question {
    background-color: var(--bg-secondary, #f7f9fa);
    padding: 15px;
    border-radius: 8px;
  }

  .question-text {
    font-size: 16px;
    font-weight: 500;
    color: var(--text-primary);
    margin: 0;
  }

  .resend-code {
    margin-top: 16px;
    text-align: center;
  }

  .resend-button {
    background: none;
    border: none;
    color: var(--accent-color, #1da1f2);
    font-size: 14px;
    cursor: pointer;
    padding: 0;
    text-decoration: underline;
  }

  .resend-button:hover {
    opacity: 0.8;
  }

  .resend-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .forgot-password-footer {
    text-align: center;
    color: var(--text-secondary, #536471);
    font-size: 14px;
    margin-top: 24px;
  }

  .forgot-password-footer a {
    color: var(--accent-color, #1da1f2);
    text-decoration: none;
    font-weight: 500;
  }

  .forgot-password-footer a:hover {
    text-decoration: underline;
  }

  /* Responsive adjustments */
  @media (max-width: 576px) {
    .forgot-password-wrapper {
      padding: 10px;
    }

    .forgot-password-card {
      padding: 30px 20px;
      border-radius: 12px;
    }

    .brand-logo {
      font-size: 24px;
    }

    .forgot-password-title {
      font-size: 20px;
    }

    .forgot-password-subtitle {
      font-size: 14px;
    }
  }
</style>
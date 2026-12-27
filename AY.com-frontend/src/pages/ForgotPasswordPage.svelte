<script lang="ts">
  import { onMount } from "svelte";
  import { link, navigate } from "svelte-routing";
  import AuthShell from "../components/layouts/AuthShell.svelte";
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


  let step = 1;
  let securityQuestion = "";
  let userId = "";

  onMount(() => {
    if(auth.isAuthenticated()) {
      navigate("/");
    }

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
      const response = await auth.resetPassword(userId, securityAnswer, newPassword, confirmPassword);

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

<AuthShell
  title="Set a new password"
  text={step === 1 ? "Step 1 of 3. We look up the security question of your account." : step === 2 ? "Step 2 of 3. Answer the question that you chose when you registered." : "Step 3 of 3. Choose the new password."}
>
  {#if message && !(isSuccess && step < 3)}
    {#key message}<Alert type={isSuccess ? "success" : "error"} {message} />{/key}
  {/if}

  {#if step === 1}
    <form on:submit|preventDefault={handleGetSecurityQuestion}>
      <Input type="email" name="email" bind:value={email} label="Email address" required />
      <Button type="submit" disabled={isLoading || !email} fullWidth={true} variant="primary">{isLoading ? "Looking..." : "Show my question"}</Button>
    </form>
  {:else if step === 2}
    <form on:submit|preventDefault={handleVerifySecurityAnswer}>
      <Input type="text" name="securityAnswer" bind:value={securityAnswer} label={securityQuestion || "Your answer"} required />
      <Button type="submit" disabled={isLoading || !securityAnswer} fullWidth={true} variant="primary">{isLoading ? "Checking..." : "Check my answer"}</Button>
    </form>
  {:else if step === 3}
    <form on:submit|preventDefault={handleResetPassword}>
      <Input type="password" name="newPassword" bind:value={newPassword} label="New password" required />
      <Input type="password" name="confirmPassword" bind:value={confirmPassword} label="New password again" required />
      <Button type="submit" disabled={isLoading || !newPassword || !confirmPassword} fullWidth={true} variant="primary">{isLoading ? "Saving..." : "Save new password"}</Button>
    </form>
  {/if}

  <p>You remember it? <a href="/login" use:link>Sign in</a></p>
</AuthShell>

<style>
  a {
    display: inline-block;
    padding: 6px 0;
    font-weight: 600;
  }
</style>

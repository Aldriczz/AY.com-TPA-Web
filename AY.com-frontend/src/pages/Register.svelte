<script lang="ts">  import { navigate } from "svelte-routing";
  import Alert from "../components/Alert.svelte";
  import Input from "../components/Input.svelte";
  import Button from "../components/Button.svelte";
  import { onMount } from "svelte";
  import "../styles/RegisterPageStyle.css";
  import { auth } from "../lib/api/auth";

  declare global {
    interface Window {
      google: {
        accounts: {
          id: {
            initialize: (config: any) => void;
            renderButton: (container: HTMLElement, options: any) => void;
            prompt: () => void;
          };
        };
      };
    }
  }

  let registrationStep = 1;

  let name = "";
  let username = "";
  let email = "";
  let gender = "";
  let password = "";
  let confirmPassword = "";
  let dateOfBirth = "";
  let securityQuestion = "";
  let securityAnswer = "";
  let subscribeToNewsletter = false;
  let message = "";
  let profilePicture: File | null = null;
  let bannerPicture: File | null = null;
  let isLoading = false;
  let isSuccess = false;
  let agreeToTerms = false;
  let recaptchaToken = "";
  let verificationCode = "";
  let verificationSent = false;
  let verificationExpiry: Date | null = null;
  let timeLeft = 300;
  let timerInterval: number;

  const genderOptions = [
    { value: "male", label: "Male" },
    { value: "female", label: "Female" },
  ];
  const securityQuestions = [
    { value: "What was the name of your first pet?", label: "What was the name of your first pet?" },
    { value: "What city were you born in?", label: "What city were you born in?" },
    { value: "What is your favorite video game?", label: "What is your favorite video game?" },
    { value: "What was the name of your first school?", label: "What was the name of your first school?" },
    { value: "What was your childhood nickname?", label: "What was your childhood nickname?" },
  ];  let mounted = false;
  let recaptchaLoaded = false;
  let recaptchaInstance: number; 
  const GOOGLE_CLIENT_ID = import.meta.env.VITE_GOOGLE_CLIENT_ID || "";

  const validateName = (name: string): string => {
    if (!name) return "Name is required";
    if (name.length < 4) return "Name must be at least 4 characters";
    if (/[^a-zA-Z\s]/.test(name)) return "Name cannot contain symbols or numbers";
    return "";
  };

  const validateEmail = (email: string): string => {
    if (!email) return "Email is required";
    if (!/^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$/.test(email))
      return "Email must follow pattern: name@domain.com";
    return "";
  };

  const validatePassword = (password: string): string => {
    if (!password) return "Password is required";
    if (password.length < 8) return "Password must be at least 8 characters";
    if (!/[A-Z]/.test(password)) return "Password must contain at least one uppercase letter";
    if (!/[a-z]/.test(password)) return "Password must contain at least one lowercase letter";
    if (!/[0-9]/.test(password)) return "Password must contain at least one number";
    if (!/[^a-zA-Z0-9]/.test(password)) return "Password must contain at least one special character";
    return "";
  };

  const validateAge = (dateOfBirth: string): string => {
    if (!dateOfBirth) return "Date of birth is required";

    const birthDate = new Date(dateOfBirth);
    const today = new Date();
    let age = today.getFullYear() - birthDate.getFullYear();
    const monthDiff = today.getMonth() - birthDate.getMonth();

    if (monthDiff < 0 || (monthDiff === 0 && today.getDate() < birthDate.getDate())) {
      age--;
    }

    if (age < 13) return "You must be at least 13 years old to register";
    return "";
  };  onMount(() => {
    setTimeout(() => {
      mounted = true;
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
      if (timerInterval) {
        clearInterval(timerInterval);
      }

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
    if (!window.google) return;

    window.google.accounts.id.initialize({
      client_id: GOOGLE_CLIENT_ID,
      callback: handleGoogleSignup,
      auto_select: false,
      cancel_on_tap_outside: true,
    });

    const googleButtonContainer = document.getElementById("google-signup-button");
    if (googleButtonContainer) {
      window.google.accounts.id.renderButton(googleButtonContainer, {
        theme: "outline",
        size: "large",
        shape: "rectangular",
        width: "100%",
        text: "signup_with",
        logo_alignment: "center",
      });
    }
  }

  async function handleGoogleSignup(response: { credential: string }) {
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
        message = authResponse.message || "Failed to sign up with Google";
      }
    } catch (error: unknown) {
      const errorMessage = error instanceof Error ? error.message : "Google signup failed";
      message = errorMessage;
    } finally {
      isLoading = false;
    }
  }

  function startVerificationTimer() {
    verificationExpiry = new Date(Date.now() + 5 * 60 * 1000);
    timeLeft = 300;

    if (timerInterval) {
      clearInterval(timerInterval);
    }

    timerInterval = window.setInterval(() => {
      if (timeLeft <= 0) {
        clearInterval(timerInterval);
        message = "Verification code has expired. Please request a new one.";
        return;
      }

      timeLeft -= 1;
    }, 1000);
  }

  function formatTimeLeft() {
    const minutes = Math.floor(timeLeft / 60);
    const seconds = timeLeft % 60;
    return `${minutes}:${seconds < 10 ? "0" : ""}${seconds}`;
  }

  $: nameError = validateName(name);
  $: emailError = validateEmail(email);
  $: passwordError = validatePassword(password);
  $: confirmPasswordError = password !== confirmPassword ? "Passwords don't match" : "";
  $: ageError = validateAge(dateOfBirth);

  $: passwordsMatch = password === confirmPassword;

  $: isStep1FormValid =
    !nameError &&
    username &&
    !emailError &&
    gender &&
    !passwordError &&
    !confirmPasswordError &&
    dateOfBirth &&
    !ageError &&
    securityQuestion &&
    securityAnswer &&
    passwordsMatch &&
    profilePicture &&
    bannerPicture &&
    agreeToTerms &&
    recaptchaToken;

  function handleProfilePictureFileChange(e: Event) {
    const target = e.target as HTMLInputElement;
    if (target.files && target.files[0]) {
      const file = target.files[0];
      if (!file.type.startsWith("image/")) {
        message = "Only image files are allowed for the profile picture.";
        profilePicture = null;
        return;
      }
      profilePicture = file;
    }
  }

  function handleBannerFileChange(e: Event) {
    const target = e.target as HTMLInputElement;
    if (target.files && target.files[0]) {
      const file = target.files[0];
      if (!file.type.startsWith("image/")) {
        message = "Only image files are allowed for the banner picture.";
        bannerPicture = null;
        return;
      }
      bannerPicture = file;
    }
  }
  function renderRecaptcha() {
    if (window.grecaptcha && document.getElementById("register-recaptcha")) {
      recaptchaLoaded = true;
      recaptchaInstance = window.grecaptcha.render("register-recaptcha", {
        "sitekey": "6LeIxAcTAAAAAJcZVRqyHh71UMIEGNQ_MXjiZKhI",
        "callback": onRecaptchaVerify,
        "theme": "light"
      });
    }
  }

  function onRecaptchaVerify(token: string) {
    recaptchaToken = token;
  }

  function resetRecaptcha() {
    if (window.grecaptcha && recaptchaInstance !== undefined) {
      window.grecaptcha.reset(recaptchaInstance);
      recaptchaToken = "";
    }
  }

  function moveToStep2() {
    if (!isStep1FormValid) {
      if (nameError) {
        message = nameError;
      } else if (emailError) {
        message = emailError;
      } else if (passwordError) {
        message = passwordError;
      } else if (confirmPasswordError) {
        message = confirmPasswordError;
      } else if (ageError) {
        message = ageError;
      } else if (!username) {
        message = "Username is required";
      } else if (!gender) {
        message = "Gender is required";
      } else if (!securityQuestion) {
        message = "Please select a security question";
      } else if (!securityAnswer) {
        message = "Please provide an answer to your security question";
      } else if (!profilePicture) {
        message = "Profile picture is required";
      } else if (!bannerPicture) {
        message = "Banner picture is required";
      } else if (!agreeToTerms) {
        message = "You must agree to the terms and conditions";
      } else if (!recaptchaToken) {
        message = "Please complete the reCAPTCHA verification";
      } else {
        message = "Please fill in all required fields";
      }
      return;
    }

    requestVerificationCode();
  }    async function requestVerificationCode() {
    isLoading = true;
    message = "";

    try {
      const response = await auth.sendVerificationCode(email);

      if (response.success) {
        verificationSent = true;
        registrationStep = 2;
        startVerificationTimer();
        message = response.message || "Verification code sent to your email. Valid for 5 minutes.";
        isSuccess = true;
      } else {
        message = response.message || "Failed to send verification code";
        isSuccess = false;
      }
    } catch (error) {
      message = "Failed to send verification code: " + (error.message || "Unknown error");
      isSuccess = false;
    } finally {
      isLoading = false;
      resetRecaptcha();
    }
  }
  async function handleVerifyCode() {
    if (!verificationCode) {
      message = "Please enter the verification code";
      return;
    }

    isLoading = true;
    message = "";
    isSuccess = false;

    try {
      const verifyResponse = await auth.validateVerificationCode(email, verificationCode);

      if (!verifyResponse.success) {
        message = verifyResponse.message || "Invalid verification code";
        isSuccess = false;
        resetRecaptcha();
        return;
      }

      const formData = new FormData();
      formData.append("name", name);
      formData.append("username", username);
      formData.append("email", email);
      formData.append("password", password);
      formData.append("confirmPassword", confirmPassword);
      formData.append("gender", gender);
      formData.append("dateOfBirth", dateOfBirth);
      formData.append("securityQuestion", securityQuestion);
      formData.append("securityAnswer", securityAnswer);
      formData.append("subscribeToNewsletter", subscribeToNewsletter.toString());

      if (profilePicture) {
        formData.append("profilePicture", profilePicture);
      }
      if (bannerPicture) {
        formData.append("bannerPicture", bannerPicture);
      }

      const registerResponse = await auth.register(formData);

      if (registerResponse.success) {
        isSuccess = true;
        message = "Account created successfully! You will be redirected to login.";

        if (timerInterval) {
          clearInterval(timerInterval);
        }        setTimeout(() => {
          navigate("/login");
        }, 2000);
      } else {
        message = registerResponse.message || "Registration failed";
        isSuccess = false;
      }
    } catch (error) {
      message = "Failed to complete registration";
      isSuccess = false;
    } finally {
      isLoading = false;
      resetRecaptcha();
    }
  }

  function goBackToStep1() {
    registrationStep = 1;
    if (timerInterval) {
      clearInterval(timerInterval);
    }
  }
</script>

<div class="register-wrapper">
  <div class="register-container">
    <div class="register-card" class:mounted>
      <div class="register-header">
        <div class="brand-logo">AY.com</div>
        <h1 class="register-title">Create an account</h1>
        <p class="register-subtitle">
          {#if registrationStep === 1}
            Join our community today
          {:else}
            Verify your email address
          {/if}
        </p>
      </div>

      <div class="register-body">
        {#if registrationStep === 1}
          <form on:submit|preventDefault={() => moveToStep2()}>
            {#if message}
              <Alert type={isSuccess ? "success" : "error"} {message} />
            {/if}

            <div class="form-group">
              <Input
                type="text"
                name="name"
                bind:value={name}
                placeholder="Name"
                label="Name"
                error={nameError}
                required
              />
            </div>

            <div class="form-group">
              <Input
                type="text"
                name="username"
                bind:value={username}
                placeholder="Username"
                label="Username"
                required
              />
            </div>

            <div class="form-group">
              <Input
                type="email"
                name="email"
                bind:value={email}
                placeholder="Email address"
                label="Email address"
                error={emailError}
                required
              />
            </div>

            <div class="form-row">
              <div class="form-col">
                <Input
                  type="password"
                  name="password"
                  bind:value={password}
                  placeholder="Password"
                  label="Password"
                  error={passwordError}
                  required
                />
              </div>

              <div class="form-col">
                <Input
                  type="password"
                  name="confirmPassword"
                  bind:value={confirmPassword}
                  placeholder="Confirm password"
                  label="Confirm password"
                  error={confirmPasswordError}
                  required
                />
              </div>
            </div>

            <div class="form-group">
              <Input
                type="date"
                name="dateOfBirth"
                bind:value={dateOfBirth}
                label="Date of Birth"
                error={ageError}
                required
              />
            </div>

            <label class="label">Gender <span class="required">*</span></label>
            <div class="radio-group">
              {#each genderOptions as option (option.value)}
                <label class="radio-option">
                  <input
                    type="radio"
                    name="gender"
                    value={option.value}
                    bind:group={gender}
                  />
                  <span>{option.label}</span>
                </label>
              {/each}
            </div>            <div class="form-group">              <label class="label" for="securityQuestion">Security Question <span class="required">*</span></label>
              <div class="select-wrapper">
                <select
                  id="securityQuestion"
                  class="select-input"
                  bind:value={securityQuestion}
                  required
                >
                  <option value="">Select a question</option>
                  {#each securityQuestions as question (question.value)}
                    <option value={question.value}>{question.label}</option>
                  {/each}
                </select>
                <div class="select-arrow"></div>
              </div>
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

            <div class="file-inputs">
              <div class="file-input-group">
                <label for="profilePicture" class="label">Profile Picture <span class="required">*</span></label>
                <div class="file-input-wrapper">
                  <input
                    type="file"
                    accept="image/*"
                    name="profilePicture"
                    id="profilePicture"
                    on:change={handleProfilePictureFileChange}
                    placeholder="Profile Picture"
                    required
                    class="file-input"
                  />
                  <label for="profilePicture" class="file-label">
                    {profilePicture ? profilePicture.name : "Choose file"}
                  </label>
                </div>
              </div>

              <div class="file-input-group">                <label for="bannerPicture" class="label">Banner Picture <span class="required">*</span></label>
                <div class="file-input-wrapper">
                  <input
                    type="file"
                    accept="image/*"
                    name="banner"
                    id="bannerPicture"
                    on:change={handleBannerFileChange}
                    placeholder="Banner Picture"
                    required
                    class="file-input"
                  />
                  <label for="bannerPicture" class="file-label">
                    {bannerPicture ? bannerPicture.name : "Choose file"}
                  </label>
                </div>
              </div>
            </div>

            <div class="terms-checkbox">
              <input type="checkbox" id="terms" bind:checked={agreeToTerms}>
              <label for="terms">
                I agree to the <a href="/terms">Terms of Service</a> and <a href="/privacy">Privacy Policy</a>
              </label>
            </div>

            <div class="newsletter-checkbox">
              <input type="checkbox" id="newsletter" bind:checked={subscribeToNewsletter}>
              <label for="newsletter">
                Subscribe to newsletters and updates
              </label>
            </div>            <div class="recaptcha-container">
              <div id="register-recaptcha"></div>
            </div>

            <Button
              type="submit"
              disabled={isLoading}
              fullWidth={true}
              variant="primary"
            >
              {isLoading ? "Processing..." : "Continue"}
            </Button>

            <div class="separator">
              <span>OR</span>
            </div>

            <div id="google-signup-button" class="google-signup-button"></div>

            <div class="landing-link">
              <a href="/landing">Return to landing page</a>
            </div>
          </form>
        {:else}
          <form on:submit|preventDefault={handleVerifyCode}>
            {#if message}
              <Alert type={isSuccess ? "success" : "error"} {message} />
            {/if}

            <div class="verification-info">
              <p>We've sent a verification code to <strong>{email}</strong></p>
              {#if timeLeft > 0}
                <p class="timer">Code expires in: <span>{formatTimeLeft()}</span></p>
              {:else}
                <p class="expired">Your code has expired</p>
              {/if}
            </div>

            <div class="form-group">
              <Input
                type="text"
                name="verificationCode"
                bind:value={verificationCode}
                placeholder="Enter verification code"
                label="Verification Code"
                required
              />
            </div>

            <Button
              type="submit"
              disabled={isLoading || !verificationCode || timeLeft <= 0}
              fullWidth={true}
              variant="primary"
            >
              {isLoading ? "Verifying..." : "Complete Registration"}
            </Button>

            <div class="verification-actions">
              <button
                type="button"
                class="text-button"
                on:click={requestVerificationCode}
                disabled={isLoading}
              >
                Resend code
              </button>

              <button
                type="button"
                class="text-button"
                on:click={goBackToStep1}
                disabled={isLoading}
              >
                Back to previous step
              </button>
            </div>
          </form>
        {/if}
      </div>

      <div class="register-footer">
        <p>Already have an account? <a href="/login">Sign in</a></p>
      </div>
    </div>
  </div>
</div>

<style>
  .register-wrapper {
    min-height: 100vh;
    width: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 20px;
    background: var(--bg-secondary, #f7f9fa);
    color: var(--text-primary);
  }

  .register-wrapper.dark {
    background: var(--bg-secondary, #16181c);
  }

  .register-container {
    width: 100%;
    max-width: 900px;
    margin: 0 auto;
  }

  .register-card {
    background-color: var(--bg-primary, #ffffff);
    border-radius: 16px;
    box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
    padding: 40px;
    opacity: 0;
    transform: translateY(20px);
    transition: opacity 0.5s ease, transform 0.5s ease;
  }

  .register-card.mounted {
    opacity: 1;
    transform: translateY(0);
  }

  .register-header {
    text-align: center;
    margin-bottom: 32px;
  }

  .brand-logo {
    font-size: 28px;
    font-weight: 700;
    color: var(--accent-color);
    margin-bottom: 16px;
  }

  .register-title {
    font-size: 24px;
    font-weight: 700;
    margin: 0 0 8px;
    color: var(--text-primary);
  }

  .register-subtitle {
    color: var(--text-secondary);
    font-size: 16px;
    margin: 0;
  }

  .register-body {
    margin-bottom: 24px;
  }

  .form-group {
    margin-bottom: 20px;
  }

  .form-row {
    display: flex;
    gap: 20px;
    margin-bottom: 20px;
  }

  .form-col {
    flex: 1;
    min-width: 0;
  }

  .label {
    display: block;
    margin-bottom: 8px;
    font-size: 14px;
    font-weight: 500;
    color: var(--text-primary);
  }

  .required {
    color: var(--error-color, #e0245e);
  }

  .radio-group {
    display: flex;
    gap: 24px;
    margin-bottom: 20px;
  }

  .radio-option {
    display: flex;
    align-items: center;
    cursor: pointer;
  }

  .radio-option input {
    margin-right: 8px;
    accent-color: var(--accent-color);
  }

  .file-inputs {
    margin-bottom: 20px;
  }

  .file-input-group {
    margin-bottom: 16px;
  }

  .file-input-wrapper {
    position: relative;
    overflow: hidden;
    display: inline-block;
    width: 100%;
  }

  .file-input {
    position: absolute;
    font-size: 100px;
    opacity: 0;
    right: 0;
    top: 0;
    cursor: pointer;
    width: 100%;
    height: 100%;
  }

  .file-label {
    display: block;
    width: 100%;
    padding: 12px 16px;
    background-color: var(--bg-secondary, #f7f9fa);
    border: 1px solid var(--border-color, #eff3f4);
    border-radius: 8px;
    cursor: pointer;
    text-overflow: ellipsis;
    white-space: nowrap;
    overflow: hidden;
    color: var(--text-secondary);
    transition: all 0.2s;
  }

  .file-label:hover {
    border-color: var(--accent-color);
  }

  .terms-checkbox {
    display: flex;
    align-items: center;
    margin-bottom: 24px;
    font-size: 14px;
  }

  .terms-checkbox input {
    margin-right: 8px;
    accent-color: var(--accent-color);
  }

  .terms-checkbox a {
    color: var(--accent-color);
    text-decoration: none;
  }

  .terms-checkbox a:hover {
    text-decoration: underline;
  }

  .newsletter-checkbox {
    display: flex;
    align-items: flex-start;
    margin-bottom: 16px;
    font-size: 14px;
  }

  .newsletter-checkbox input {
    margin-right: 8px;
    margin-top: 3px;
    accent-color: var(--accent-color);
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

  .google-signup-button {
    width: 100%;
    margin-bottom: 20px;
    display: flex;
    justify-content: center;
  }

  .recaptcha-container {
    margin-bottom: 24px;
    display: flex;
    justify-content: center;
  }

  .verification-info {
    text-align: center;
    margin-bottom: 24px;
  }

  .timer {
    font-size: 14px;
    color: var(--text-secondary);
  }

  .timer span {
    font-weight: bold;
    color: var(--accent-color);
  }

  .expired {
    color: var(--error-color);
    font-weight: 500;
  }

  .verification-actions {
    display: flex;
    justify-content: space-between;
    margin-top: 20px;
  }

  .text-button {
    background: none;
    border: none;
    color: var(--accent-color);
    text-decoration: underline;
    cursor: pointer;
    padding: 0;
    font-size: 14px;
  }

  .text-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .register-footer {
    text-align: center;
    color: var(--text-secondary);
    font-size: 14px;
  }

  .register-footer a {
    color: var(--accent-color);
    text-decoration: none;
    font-weight: 500;
  }

  .register-footer a:hover {
    text-decoration: underline;
  }

  /* Select input styling */
  .select-wrapper {
    position: relative;
    width: 100%;
  }

  .select-input {
    width: 100%;
    padding: 0.75rem 1rem;
    border: 1px solid #e2e8f0;
    border-radius: 0.375rem;
    background-color: #fff;
    color: #4a5568;
    font-size: 1rem;
    appearance: none;
    cursor: pointer;
    transition: all 0.2s;
  }

  .select-input:focus {
    outline: none;
    border-color: #4299e1;
    box-shadow: 0 0 0 3px rgba(66, 153, 225, 0.5);
  }

  .select-arrow {
    position: absolute;
    top: 50%;
    right: 1rem;
    transform: translateY(-50%);
    width: 0;
    height: 0;
    border-left: 5px solid transparent;
    border-right: 5px solid transparent;
    border-top: 5px solid #4a5568;
    pointer-events: none;
  }

  /* For dark mode */
  :global(.dark) .select-input {
    background-color: #2d3748;
    border-color: #4a5568;
    color: #e2e8f0;
  }

  :global(.dark) .select-arrow {
    border-top-color: #e2e8f0;
  }

  /* Responsive adjustments */
  @media (max-width: 768px) {
    .register-card {
      padding: 30px;
    }

    .form-row {
      flex-direction: column;
      gap: 16px;
    }
  }

  @media (max-width: 480px) {
    .register-wrapper {
      padding: 10px;
    }

    .register-card {
      padding: 20px;
      border-radius: 12px;
    }

    .brand-logo {
      font-size: 24px;
    }

    .register-title {
      font-size: 20px;
    }

    .register-subtitle {
      font-size: 14px;
    }

    .radio-group {
      gap: 16px;
    }
  }
</style>

<script lang="ts">  import { link, navigate } from "svelte-routing";
  import Alert from "../components/Alert.svelte";
  import Input from "../components/Input.svelte";
  import Button from "../components/Button.svelte";
  import AuthShell from "../components/layouts/AuthShell.svelte";
  import { onMount, tick } from "svelte";
  import { get } from "svelte/store";
  import { theme } from "../lib/store/themeStore";
  import { auth } from "../lib/api/auth";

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
  ];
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

      recaptchaInstance = window.grecaptcha.render("register-recaptcha", {
        "sitekey": "6LeIxAcTAAAAAJcZVRqyHh71UMIEGNQ_MXjiZKhI",
        "callback": onRecaptchaVerify,
        "theme": get(theme)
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
      message = "Failed to send verification code: " + (error instanceof Error ? error.message : "Unknown error");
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
    // The first step is built again, so its check needs a new widget.
    tick().then(renderRecaptcha);
  }
</script>

<AuthShell
  title={registrationStep === 1 ? "Create an account" : "Check your email"}
  text={registrationStep === 1 ? "Every field with a star is needed. We send a code to your email next." : ""}
>
  {#if registrationStep === 1}
    <form on:submit|preventDefault={() => moveToStep2()}>
      <fieldset>
        <legend>You</legend>
        <Input type="text" name="name" bind:value={name} label="Name" error={nameError} required />
        <Input type="text" name="username" bind:value={username} label="Username" required />
        <Input type="date" name="dateOfBirth" bind:value={dateOfBirth} label="Date of birth" error={ageError} required />
        <div class="field" role="radiogroup" aria-labelledby="gender-label">
          <span class="label" id="gender-label">Gender <span class="required" aria-hidden="true">*</span></span>
          <div class="radios">
            {#each genderOptions as option (option.value)}
              <label class="check">
                <input type="radio" name="gender" value={option.value} bind:group={gender} />
                <span>{option.label}</span>
              </label>
            {/each}
          </div>
        </div>
      </fieldset>

      <fieldset>
        <legend>Signing in</legend>
        <Input type="email" name="email" bind:value={email} label="Email address" error={emailError} required />
        <Input type="password" name="password" bind:value={password} label="Password" error={passwordError} required />
        <p class="hint under">At least 8 characters, with a capital letter, a small letter, a number and a symbol.</p>
        <Input type="password" name="confirmPassword" bind:value={confirmPassword} label="Password again" error={confirmPasswordError} required />
        <div class="field">
          <label for="securityQuestion">Security question <span class="required" aria-hidden="true">*</span></label>
          <select id="securityQuestion" class="input" bind:value={securityQuestion} required>
            <option value="">Choose a question</option>
            {#each securityQuestions as question (question.value)}
              <option value={question.value}>{question.label}</option>
            {/each}
          </select>
        </div>
        <Input type="text" name="securityAnswer" bind:value={securityAnswer} label="Your answer" required />
      </fieldset>

      <fieldset>
        <legend>Pictures</legend>
        <div class="field">
          <label for="profilePicture">Profile picture <span class="required" aria-hidden="true">*</span></label>
          <input class="input" type="file" accept="image/*" name="profilePicture" id="profilePicture" on:change={handleProfilePictureFileChange} required />
        </div>
        <div class="field">
          <label for="bannerPicture">Banner <span class="required" aria-hidden="true">*</span></label>
          <input class="input" type="file" accept="image/*" name="banner" id="bannerPicture" on:change={handleBannerFileChange} required />
        </div>
      </fieldset>

      <div>
        <label class="check">
          <input type="checkbox" id="terms" bind:checked={agreeToTerms}>
          <span>I agree to the terms of service and the privacy policy. <span class="hint">Both texts are not published yet.</span></span>
        </label>
        <label class="check">
          <input type="checkbox" id="newsletter" bind:checked={subscribeToNewsletter}>
          <span>Send me the newsletter</span>
        </label>
      </div>

      <div class="recaptcha"><div id="register-recaptcha"></div></div>

      {#if message}
        {#key message}<Alert type={isSuccess ? "success" : "error"} {message} />{/key}
      {/if}

      <Button type="submit" disabled={isLoading} fullWidth={true} variant="primary">{isLoading ? "Sending..." : "Send me the code"}</Button>
      {#if GOOGLE_CLIENT_ID}
        <div id="google-signup-button" class="google"></div>
      {/if}
    </form>
  {:else}
    <form on:submit|preventDefault={handleVerifyCode}>
      <p>
        We sent a code to <strong>{email}</strong>.
        {#if timeLeft > 0}
          It works for <span class="clock">{formatTimeLeft()}</span> more minutes.
        {:else}
          It has expired, ask for a new one.
        {/if}
      </p>

      {#if message}
        {#key message}<Alert type={isSuccess ? "success" : "error"} {message} />{/key}
      {/if}

      <Input type="text" name="verificationCode" bind:value={verificationCode} label="Code" required />

      <Button type="submit" disabled={isLoading || !verificationCode || timeLeft <= 0} fullWidth={true} variant="primary">{isLoading ? "Checking..." : "Create my account"}</Button>

      <div class="again">
        <button type="button" class="link-btn" on:click={requestVerificationCode} disabled={isLoading}>Send a new code</button>
        <button type="button" class="link-btn" on:click={goBackToStep1} disabled={isLoading}>Change my details</button>
      </div>
    </form>
  {/if}

  <p>Already have an account? <a href="/login" use:link>Sign in</a></p>
</AuthShell>

<style>
  fieldset {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--s4);
    padding-bottom: var(--s5);
    border: 0;
    border-bottom: 1px solid var(--border-color);
  }

  legend {
    margin-bottom: var(--s3);
    font-family: var(--font-head);
    font-weight: 700;
    font-size: var(--t-lg);
  }

  .under {
    margin-top: -10px;
  }

  .radios {
    display: flex;
    flex-wrap: wrap;
    gap: 0 var(--s5);
  }

  .check {
    display: flex;
    gap: var(--s3);
    padding: 11px 0;
  }

  .check input {
    margin-top: 3px;
  }

  .recaptcha {
    min-height: 78px;
    overflow: hidden;
  }

  .google {
    min-height: 44px;
  }

  .clock {
    font-weight: 700;
    font-variant-numeric: tabular-nums;
  }

  .again {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 0 var(--s4);
  }

  p > a {
    display: inline-block;
    padding: 6px 0;
    font-weight: 600;
  }

  @media (max-width: 340px) {
    .recaptcha > div {
      transform: scale(0.94);
      transform-origin: 0 0;
    }
  }
</style>

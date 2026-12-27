<script lang="ts">
    import type { User } from "../../lib/interface/interfaces";
    import Avatar from "../Avatar.svelte";
    import Button from "../Button.svelte";
    import Alert from "../Alert.svelte";
    import VerifiedBadge from "../VerifiedBadge.svelte";
    import { userAPI } from "../../lib/api/user";

    export let user: User;

    let identityCardNumber: string = "";
    let reason: string = "";
    let facePicture: File | null = null;
    let submitting: boolean = false;
    let formError: string = "";
    let formSuccess: string = "";

    const isPremiumUser: boolean = user?.is_verified || false;

    function handleFacePictureChange(event: Event) {
        const target = event.target as HTMLInputElement;
        if (target.files && target.files[0]) {
            const file = target.files[0];
            if (!file.type.startsWith("image/")) {
                formError = "Only image files are allowed for the face picture.";
                facePicture = null;
                return;
            }
            facePicture = file;
        }
    }

    async function handlePremiumRequest(event: Event) {
        event.preventDefault();
        formError = "";
        formSuccess = "";

        if (!identityCardNumber || !reason || !facePicture) {
            formError = "Please fill in all required fields.";
            return;
        }

        submitting = true;

        try {
            const formData = new FormData();
            formData.append("userId", user.user_id);
            formData.append("identityCardNumber", identityCardNumber);
            formData.append("reason", reason);
            formData.append("facePicture", facePicture);

            const response = await userAPI.createPremiumRequest(formData);

            if (response.success) {
                formSuccess = "Premium verification request submitted successfully!";
                identityCardNumber = "";
                reason = "";
                facePicture = null;
                const fileInput = document.getElementById("face-picture") as HTMLInputElement;
                if (fileInput) fileInput.value = "";
            } else {
                formError = response.message || "Failed to submit premium verification request.";
            }
        } catch (err) {
            formError = "An error occurred while submitting your premium verification request." + err;
        } finally {
            submitting = false;
        }
    }
</script>

<main>
  <div class="page-head">
    <div class="page-title">
      <h1>Premium</h1>
    </div>
  </div>

  <section class="sheet result">
    <span class="person">
      <Avatar src={user.profile_picture_url} name={user.name} size={56} />
      <span class="person-text">
        <span class="person-name">{user.name}<VerifiedBadge size="medium" /></span>
        <span class="person-sub">@{user.username}</span>
      </span>
    </span>
    {#if isPremiumUser}
      <p><strong>Your account is verified.</strong> The mark stands next to your name on every post, profile and list.</p>
    {:else}
      <p>With Premium the verified mark stands next to your name on every post, profile and list. An admin compares your photo with your request and says yes or no.</p>
    {/if}
  </section>

  {#if !isPremiumUser}
    <h2>Your request</h2>
    <form on:submit={handlePremiumRequest}>
      <div class="field">
        <label for="identity-card">National identity card number</label>
        <input class="input" id="identity-card" name="identityCard" type="text" autocomplete="off" bind:value={identityCardNumber} required aria-describedby="identity-hint" />
        <p class="hint" id="identity-hint">The number is encrypted before it is saved.</p>
      </div>

      <div class="field">
        <label for="reason">Why should your account be verified?</label>
        <textarea class="input" id="reason" bind:value={reason} rows="3" required></textarea>
      </div>

      <div class="field">
        <label for="face-picture">A clear photo of your face</label>
        <input class="input" id="face-picture" type="file" accept="image/*" on:change={handleFacePictureChange} required />
        {#if facePicture}
          <img src={URL.createObjectURL(facePicture)} alt="The one that you chose" />
        {/if}
      </div>

      {#if formError}
        <Alert type="error" message={formError} />
      {/if}
      {#if formSuccess}
        <Alert type="success" message={formSuccess} />
      {/if}

      <Button type="submit" disabled={submitting} variant="primary">{submitting ? "Sending..." : "Send request"}</Button>
    </form>
  {/if}
</main>

<style>
  .result {
    display: grid;
    gap: var(--s4);
    margin-bottom: var(--s6);
    padding: var(--s5);
  }

  .result .person-name {
    font-family: var(--font-head);
    font-size: var(--t-lg);
  }

  .result p {
    max-width: 56ch;
    color: var(--text-secondary);
  }

  .result strong {
    color: var(--text-primary);
  }

  h2 {
    margin-bottom: var(--s4);
    font-size: var(--t-lg);
  }

  form {
    display: grid;
    justify-items: start;
    gap: 20px;
    max-width: 520px;
  }

  .field {
    width: 100%;
  }

  form > :global(.alert) {
    width: 100%;
    margin: 0;
  }

  img {
    width: 140px;
    aspect-ratio: 1;
    border-radius: var(--r2);
    object-fit: cover;
  }
</style>

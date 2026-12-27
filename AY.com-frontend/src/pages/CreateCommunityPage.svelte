<script lang="ts">
  import { onMount } from "svelte";
  import { navigate } from "svelte-routing";
  import { community } from "../lib/api/community";
  import type { Category, User } from "../lib/interface/interfaces";
  import Alert from "../components/Alert.svelte";
  import Icon from "../components/Icon.svelte";
  import SideLayout from "../components/layouts/SideLayout.svelte";

  export let user: User;

  // Form data
  let name = "";
  let description = "";
  let selectedCategory = "";
  let ruleDescription = "";
  let logoFile: File | null = null;
  let bannerFile: File | null = null;
  let logoPreview = "";
  let bannerPreview = "";

  let isSubmitting = false;
  let errorMessage = "";
  let successMessage = "";
  let categories: Category[] = [];
  let isFormValid = false;

  let nameValid = false;
  let descriptionValid = false;
  let categoryValid = false;
  let logoValid = false;
  let bannerValid = false;
  let rulesValid = false;

  $: {
    nameValid = name.trim().length > 0;
    descriptionValid = description.trim().length > 0;
    categoryValid = selectedCategory.trim().length > 0;
    logoValid = logoFile !== null;
    bannerValid = bannerFile !== null;
    rulesValid = ruleDescription.trim().length > 0;

    isFormValid = nameValid && descriptionValid && categoryValid &&
                 logoValid && bannerValid && rulesValid;
  }

  onMount(async () => {
    try {
      const response = await community.getAllCategories();
      if (response.success) {
        categories = response.data.categories;
      } else {
        errorMessage = "Failed to load categories. Please try again later.";
      }
    } catch (error) {
      console.error("Failed to fetch categories:", error);
      errorMessage = "Failed to load categories. Please check your connection and try again.";
    }
  });

  function handleLogoChange(event: Event) {
    const input = event.target as HTMLInputElement;
    if (input.files && input.files[0]) {
      logoFile = input.files[0];

      const reader = new FileReader();
      reader.onload = (e) => {
        logoPreview = e.target?.result as string;
      };
      reader.readAsDataURL(logoFile);
    }
  }

  function handleBannerChange(event: Event) {
    const input = event.target as HTMLInputElement;
    if (input.files && input.files[0]) {
      bannerFile = input.files[0];

      const reader = new FileReader();
      reader.onload = (e) => {
        bannerPreview = e.target?.result as string;
      };
      reader.readAsDataURL(bannerFile);
    }
  }

  async function handleSubmit() {
    if (!isFormValid) return;

    try {
      isSubmitting = true;
      errorMessage = "";

      const formData = new FormData();
      formData.append("communityName", name);
      formData.append("communityDescription", description);
      formData.append("categoryId", selectedCategory);
      formData.append("ruleDescription", ruleDescription);

      if (logoFile) {
        formData.append("communityLogo", logoFile);
      }

      if (bannerFile) {
        formData.append("communityBanner", bannerFile);
      }

      const response = await community.createCommunity(formData);

      if (response.success) {
        successMessage = "Community creation request submitted successfully! Your community is pending admin approval.";
        setTimeout(() => {
          navigate("/communities");
        }, 3000);
      } else {
        errorMessage = response.message || "Failed to create community. Please try again later.";
      }
    } catch (error) {
      console.error("Error submitting community creation form:", error);
      errorMessage = "An error occurred while creating the community. Please try again later.";
    } finally {
      isSubmitting = false;
    }
  }

  function cancelCreate() {
    navigate("/communities");
  }
</script>

<SideLayout {user} currentPath="/communities/new">
  <main>
    <div class="page-head">
      <div class="page-title">
        <button type="button" class="icon-btn" aria-label="Back to communities" on:click={cancelCreate}><Icon name="back" /></button>
        <h1>Start a community</h1>
      </div>
    </div>

    <p class="intro">An admin reads every request. Your community opens after the approval.</p>

    <form on:submit|preventDefault={handleSubmit}>
      <div class="field">
        <label for="name">Name <span class="required" aria-hidden="true">*</span></label>
        <input class="input" type="text" id="name" bind:value={name} required class:error={!nameValid && name.length > 0} />
        {#if !nameValid && name.length > 0}<p class="field-error">A name needs at least one letter.</p>{/if}
      </div>

      <div class="field">
        <label for="description">What is it for? <span class="required" aria-hidden="true">*</span></label>
        <textarea class="input" id="description" bind:value={description} rows="3" required class:error={!descriptionValid && description.length > 0}></textarea>
        {#if !descriptionValid && description.length > 0}<p class="field-error">Write at least one word.</p>{/if}
      </div>

      <div class="field">
        <label for="category">Category <span class="required" aria-hidden="true">*</span></label>
        <select class="input" id="category" bind:value={selectedCategory} required>
          <option value="">Choose a category</option>
          {#each categories || [] as category (category.category_id)}
            <option value={category.category_id}>{category.category_name}</option>
          {/each}
        </select>
      </div>

      <div class="field">
        <label for="rules">Rules <span class="required" aria-hidden="true">*</span></label>
        <textarea class="input" id="rules" bind:value={ruleDescription} rows="3" required class:error={!rulesValid && ruleDescription.length > 0}></textarea>
        {#if !rulesValid && ruleDescription.length > 0}<p class="field-error">Write at least one rule.</p>{/if}
      </div>

      <div class="field">
        <label for="logo">Picture <span class="required" aria-hidden="true">*</span></label>
        <input class="input" type="file" id="logo" accept="image/*" on:change={handleLogoChange} required />
        {#if logoPreview}<img class="logo" src={logoPreview} alt="The community, before sending" />{/if}
      </div>

      <div class="field">
        <label for="banner">Banner <span class="required" aria-hidden="true">*</span></label>
        <input class="input" type="file" id="banner" accept="image/*" on:change={handleBannerChange} required />
        {#if bannerPreview}<img class="banner" src={bannerPreview} alt="The banner, before sending" />{/if}
      </div>

      {#if errorMessage}
        {#key errorMessage}<Alert type="error" message={errorMessage} autoDismiss={false} />{/key}
      {/if}
      {#if successMessage}
        <Alert type="success" message={successMessage} />
      {/if}

      <div class="actions">
        <button type="submit" class="btn primary" disabled={!isFormValid || isSubmitting}>{isSubmitting ? "Sending..." : "Send request"}</button>
        <button type="button" class="btn" on:click={cancelCreate}>Cancel</button>
      </div>
      {#if !isFormValid}<p class="hint">Fill in every field to send the request.</p>{/if}
    </form>
  </main>
</SideLayout>

<style>
  .intro {
    margin-bottom: var(--s5);
    color: var(--text-secondary);
  }

  form {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 20px;
    max-width: 560px;
  }

  form > :global(.alert) {
    margin: 0;
  }

  .logo {
    width: 96px;
    aspect-ratio: 1;
    border-radius: var(--r2);
    object-fit: cover;
  }

  .banner {
    width: 100%;
    aspect-ratio: 3 / 1;
    border-radius: var(--r2);
    object-fit: cover;
  }
</style>

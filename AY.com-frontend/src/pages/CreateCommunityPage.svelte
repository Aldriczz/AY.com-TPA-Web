<script lang="ts">
  import { onMount } from "svelte";
  import { navigate } from "svelte-routing";
  import { community } from "../lib/api/community";
  import type { Category } from "../lib/interface/interfaces";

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

<div class="create-community-container">
  <div class="page-header">
    <button type="button" class="back-button" on:click={cancelCreate}>
      <svg width="24" height="24" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
        <path d="M19 12H5" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
        <path d="M12 19L5 12L12 5" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
      </svg>
      <span>Back</span>
    </button>
    <h1>Create Community</h1>
  </div>

  {#if errorMessage}
    <div class="error-message">{errorMessage}</div>
  {/if}

  {#if successMessage}
    <div class="success-message">{successMessage}</div>
  {/if}

  <form on:submit|preventDefault={handleSubmit}>
    <div class="form-group">
      <label for="name">Community Name<span class="required">*</span></label>
      <input
        type="text"
        id="name"
        bind:value={name}
        required
        class:error={!nameValid && name.length > 0}
      />
      {#if !nameValid && name.length > 0}
        <div class="validation-error">Community name is required</div>
      {/if}
    </div>

    <div class="form-group">
      <label for="description">Description<span class="required">*</span></label>
      <textarea
        id="description"
        bind:value={description}
        rows="4"
        required
        class:error={!descriptionValid && description.length > 0}
      ></textarea>
      {#if !descriptionValid && description.length > 0}
        <div class="validation-error">Description is required</div>
      {/if}
    </div>

    <div class="form-group">
      <label for="category">Category<span class="required">*</span></label>
      <select
        id="category"
        bind:value={selectedCategory}
        required
        class:error={!categoryValid && selectedCategory.length > 0}
      >
        <option value="">-- Select a category --</option>
        {#each categories as category}
          <option value={category.category_id}>{category.category_name}</option>
        {/each}
      </select>
      {#if !categoryValid && selectedCategory.length > 0}
        <div class="validation-error">Category is required</div>
      {/if}
    </div>

    <div class="form-group">
      <label for="rules">Community Rules<span class="required">*</span></label>
      <textarea
        id="rules"
        bind:value={ruleDescription}
        rows="4"
        required
        class:error={!rulesValid && ruleDescription.length > 0}
      ></textarea>
      {#if !rulesValid && ruleDescription.length > 0}
        <div class="validation-error">Community rules are required</div>
      {/if}
    </div>

    <div class="form-group">
      <label for="logo">Community Icon<span class="required">*</span></label>
      <input
        type="file"
        id="logo"
        accept="image/*"
        on:change={handleLogoChange}
        required
        class:error={!logoValid && logoFile !== null}
      />
      {#if logoPreview}
        <div class="image-preview">
          <img src={logoPreview} alt="Logo preview" class="logo-preview" />
        </div>
      {/if}
    </div>

    <div class="form-group">
      <label for="banner">Community Banner<span class="required">*</span></label>
      <input
        type="file"
        id="banner"
        accept="image/*"
        on:change={handleBannerChange}
        required
        class:error={!bannerValid && bannerFile !== null}
      />
      {#if bannerPreview}
        <div class="image-preview">
          <img src={bannerPreview} alt="Banner preview" class="banner-preview" />
        </div>
      {/if}
    </div>

    <div class="form-actions">
      <button type="button" class="cancel-button" on:click={cancelCreate}>Cancel</button>
      <button
        type="submit"
        class="submit-button"
        disabled={!isFormValid || isSubmitting}
      >
        {isSubmitting ? "Creating..." : "Create Community"}
      </button>
    </div>
  </form>

  <div class="info-note">
    <p>Note: All community creation requests require admin approval before they become active.</p>
  </div>
</div>

<style>
  .create-community-container {
    max-width: 800px;
    margin: 0 auto;
    padding: 24px;
  }

  .page-header {
    display: flex;
    align-items: center;
    margin-bottom: 24px;
    padding-bottom: 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .back-button {
    display: flex;
    align-items: center;
    background: none;
    border: none;
    color: var(--text-secondary);
    padding: 8px;
    border-radius: 50%;
    cursor: pointer;
    margin-right: 16px;
    transition: background-color 0.2s;
  }

  .back-button:hover {
    background-color: var(--bg-hover);
    color: var(--text-primary);
  }

  .back-button span {
    margin-left: 4px;
  }

  h1 {
    font-size: 24px;
    font-weight: 700;
    margin: 0;
  }

  .form-group {
    margin-bottom: 20px;
  }

  label {
    display: block;
    font-weight: 600;
    margin-bottom: 8px;
  }

  .required {
    color: var(--error-color);
    margin-left: 4px;
  }

  input[type="text"],
  textarea,
  select {
    width: 100%;
    padding: 12px;
    border: 1px solid var(--border-color);
    border-radius: 8px;
    background-color: var(--bg-secondary);
    color: var(--text-primary);
    font-size: 16px;
    transition: border-color 0.2s;
  }

  input[type="file"] {
    padding: 8px;
    border: 1px dashed var(--border-color);
    border-radius: 8px;
    background-color: var(--bg-secondary);
    color: var(--text-primary);
    width: 100%;
    cursor: pointer;
  }

  input:focus,
  textarea:focus,
  select:focus {
    border-color: var(--accent-color);
    outline: none;
  }

  .error {
    border-color: var(--error-color) !important;
  }

  .validation-error {
    color: var(--error-color);
    font-size: 14px;
    margin-top: 4px;
  }

  .error-message {
    background-color: rgba(255, 0, 0, 0.1);
    color: var(--error-color);
    padding: 12px;
    border-radius: 8px;
    margin-bottom: 20px;
  }

  .success-message {
    background-color: rgba(0, 128, 0, 0.1);
    color: var(--success-color);
    padding: 12px;
    border-radius: 8px;
    margin-bottom: 20px;
  }

  .image-preview {
    margin-top: 12px;
    border-radius: 8px;
    overflow: hidden;
    border: 1px solid var(--border-color);
  }

  .logo-preview {
    width: 80px;
    height: 80px;
    object-fit: cover;
    display: block;
  }

  .banner-preview {
    width: 100%;
    max-height: 200px;
    object-fit: cover;
    display: block;
  }

  .form-actions {
    display: flex;
    justify-content: flex-end;
    gap: 16px;
    margin-top: 32px;
  }

  button {
    padding: 12px 24px;
    border-radius: 8px;
    font-weight: 600;
    font-size: 16px;
    cursor: pointer;
    transition: background-color 0.2s, opacity 0.2s;
  }

  .cancel-button {
    background-color: var(--bg-secondary);
    color: var(--text-primary);
    border: 1px solid var(--border-color);
  }

  .submit-button {
    background-color: var(--accent-color);
    color: white;
    border: none;
  }

  .submit-button:hover {
    background-color: var(--accent-hover-color);
  }

  .submit-button:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  .info-note {
    margin-top: 32px;
    padding: 16px;
    background-color: var(--bg-secondary);
    border-radius: 8px;
    font-size: 14px;
    color: var(--text-secondary);
    border-left: 4px solid var(--accent-color);
  }

  @media (max-width: 768px) {
    .create-community-container {
      padding: 16px;
    }

    .form-actions {
      flex-direction: column;
    }

    .cancel-button, .submit-button {
      width: 100%;
    }
  }
</style>
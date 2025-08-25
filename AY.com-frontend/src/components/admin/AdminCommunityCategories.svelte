<script lang="ts">
  import { onMount } from "svelte";
  import type { Category } from "../../lib/interface/interfaces";
  import Alert from "../Alert.svelte";
  import { community } from "../../lib/api/community";
  import { formatExactTimestamp } from "../../utils/helper";

  let categories: Category[] = [];
  let isLoading = true;
  let error = "";
  let success = "";

  let showForm = false;
  let isEditing = false;
  let currentCategoryId = "";
  let categoryName = "";

  onMount(async () => {
    await loadCategories();
  });

  async function loadCategories() {
    try {
      isLoading = true;
      error = "";

      const response =  await community.getAllCategories();
      if (response.success) {
        categories = response.data.categories as Category[];
      } else {
        error = "Failed to load community categories: " + response.message;
      }

    } catch (err) {
      error = "An error occurred while loading community categories" + err;
    } finally {
      isLoading = false;
    }
  }

  function openCreateForm() {
    isEditing = false;
    currentCategoryId = "";
    categoryName = "";
    showForm = true;
  }

  function openEditForm(category: Category) {
    isEditing = true;
    currentCategoryId = category.category_id;
    categoryName = category.category_name;
    showForm = true;
  }

  function closeForm() {
    showForm = false;
  }

  async function handleSubmit() {
    if (!validateForm()) return;

    try {
      error = "";
      success = "";

      if (isEditing) {
        const response = await community.updateCategory(currentCategoryId, categoryName);
        if (response.success) {
          success = response.message;
          categories = categories.map(c =>
            c.category_id === currentCategoryId
              ? { ...c, category_name: categoryName }
              : c
          );
        } else {
          error = response.message || "Failed to update category";
          return;
        }
      } else {

        const response = await community.createCategory(categoryName);
        if(response.success) {
          success = response.message;
          await loadCategories();
        } else {
          error = response.message || "Failed to create category";
          return;
        }
      }

      closeForm();
    } catch (err) {
      error = `An error occurred while ${isEditing ? "updating" : "creating"} the community category` + err;
    }
  }

  async function handleDelete(category: Category) {
    try {
      if (!confirm(`Are you sure you want to delete the "${category.category_name}" category?`)) {
        return;
      }

      error = "";
      success = "";

      const response = await community.deleteCategory(category.category_id);
      if(response.success) {
        success = response.message;
        categories = categories.filter(c => c.category_id !== category.category_id);
      } else {
        error = response.message || "Failed to delete category";
        return;
      }
    } catch (err) {
      error = "An error occurred while deleting the category" + err;
    }
  }

  function validateForm(): boolean {
    error = "";

    if (!categoryName.trim()) {
      error = "Category name is required";
      return false;
    }

    const duplicate = categories.find(c =>
      c.category_name.toLowerCase() === categoryName.toLowerCase() &&
      c.category_id !== currentCategoryId
    );

    if (duplicate) {
      error = `A category with the name "${categoryName}" already exists`;
      return false;
    }

    return true;
  }

</script>

<div class="admin-community-categories">
  <div class="header">
    <h2>Community Categories</h2>
    <button type="button" class="add-button" on:click={openCreateForm}>
      <span class="icon">+</span> Add New Category
    </button>
  </div>

  {#if error}
    <Alert type="error" message={error} />
  {/if}

  {#if success}
    <Alert type="success" message={success} />
  {/if}

  {#if isLoading}
    <div class="loading">
      <div class="loading-spinner"></div>
      <p>Loading categories...</p>
    </div>
  {:else if categories.length === 0}
    <div class="empty-state">
      <p>No community categories found</p>
      <button type="button" class="add-button-centered" on:click={openCreateForm}>
        Add your first category
      </button>
    </div>
  {:else}
    <div class="categories-table-container">
      <table class="categories-table">
        <thead>
          <tr>
            <th>Name</th>
            <th>Created</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          {#each categories as category (category.category_id)}
            <tr>
              <td>{category.category_name}</td>
              <td>{formatExactTimestamp(category.created_at)}</td>
              <td>
                <div class="actions">
                  <button type="button" class="action-button edit" on:click={() => openEditForm(category)}>
                    Edit
                  </button>
                  <button type="button" class="action-button delete" on:click={() => handleDelete(category)}>
                    Delete
                  </button>
                </div>
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {/if}

  {#if showForm}
    <div class="modal-overlay" on:click={closeForm}  role="button" tabindex="0" on:keydown={()=>{}}>
      <div class="modal-content" on:click|stopPropagation role="button" tabindex="0" on:keydown={()=>{}}>
        <div class="modal-header">
          <h3>{isEditing ? "Edit" : "Add"} Community Category</h3>
          <button type="button" class="close-button" on:click={closeForm}>✕</button>
        </div>
        <form on:submit|preventDefault={handleSubmit}>
          <div class="form-group">
            <label for="category-name">Category Name*</label>
            <input
              id="category-name"
              type="text"
              bind:value={categoryName}
              placeholder="Enter category name"
              required
            />
          </div>

          <div class="form-actions">
            <button type="submit" class="submit-button">
              {isEditing ? "Update" : "Create"} Category
            </button>
            <button type="button" class="cancel-button" on:click={closeForm}>
              Cancel
            </button>
          </div>
        </form>
      </div>
    </div>
  {/if}
</div>

<style>
  .admin-community-categories {
    width: 100%;
    position: relative;
  }

  .header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 20px;
  }

  h2 {
    margin: 0;
    color: var(--text-primary);
  }

  .add-button {
    background-color: var(--accent-color);
    color: white;
    border: none;
    border-radius: 30px;
    padding: 10px 20px;
    cursor: pointer;
    font-weight: 600;
    display: flex;
    align-items: center;
    gap: 8px;
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
    transition: all 0.3s ease;
    letter-spacing: 0.3px;
  }

  .add-button:hover {
    background-color: #0e8dd6;
    transform: translateY(-2px);
    box-shadow: 0 4px 8px rgba(0, 0, 0, 0.15);
  }

  .add-button:active {
    transform: translateY(0);
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  }

  .icon {
    font-size: 18px;
    font-weight: bold;
  }

  .loading {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 40px 0;
  }

  .loading-spinner {
    width: 40px;
    height: 40px;
    border: 4px solid rgba(0, 0, 0, 0.1);
    border-left-color: var(--accent-color);
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin-bottom: 10px;
  }

  @keyframes spin {
    to { transform: rotate(360deg); }
  }

  .empty-state {
    text-align: center;
    padding: 40px;
    color: var(--text-secondary);
    background-color: var(--bg-secondary);
    border-radius: 8px;
  }

  .add-button-centered {
    background-color: var(--accent-color);
    color: white;
    border: none;
    border-radius: 30px;
    padding: 12px 24px;
    cursor: pointer;
    font-weight: 600;
    margin-top: 15px;
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
    transition: all 0.3s ease;
    letter-spacing: 0.3px;
  }

  .add-button-centered:hover {
    background-color: #0e8dd6;
    transform: translateY(-2px);
    box-shadow: 0 4px 8px rgba(0, 0, 0, 0.15);
  }

  .categories-table-container {
    width: 100%;
    overflow-x: auto;
    border-radius: 8px;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
  }

  .categories-table {
    width: 100%;
    border-collapse: collapse;
  }

  th, td {
    padding: 12px 15px;
    text-align: left;
  }

  th {
    background-color: var(--bg-secondary);
    color: var(--text-primary);
    font-weight: 600;
    border-bottom: 1px solid var(--border-color);
  }

  td {
    border-bottom: 1px solid var(--border-color);
    color: var(--text-primary);
  }

  tr:hover {
    background-color: var(--bg-hover);
  }

  .actions {
    display: flex;
    gap: 8px;
    flex-wrap: wrap;
  }

  .action-button {
    padding: 7px 12px;
    border: none;
    border-radius: 6px;
    font-size: 12px;
    font-weight: 500;
    cursor: pointer;
    transition: all 0.15s ease;
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
    letter-spacing: 0.2px;
    display: flex;
    align-items: center;
    gap: 4px;
  }

  .action-button.edit {
    background-color: #e3f2fd;
    color: #1976d2;
  }

  .action-button.edit:hover {
    background-color: #bbdefb;
    transform: translateY(-1px);
  }

  .action-button.delete {
    background-color: #ffebee;
    color: #d32f2f;
  }

  .action-button.delete:hover {
    background-color: #ffcdd2;
    transform: translateY(-1px);
  }

  .modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: rgba(0, 0, 0, 0.5);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
  }

  .modal-content {
    background-color: var(--bg-primary);
    border-radius: 12px;
    width: 90%;
    max-width: 500px;
    overflow: hidden;
    box-shadow: 0 10px 25px rgba(0, 0, 0, 0.15);
  }

  .modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 18px 24px;
    border-bottom: 1px solid var(--border-color);
    background-color: var(--bg-secondary, #f9f9f9);
  }

  .modal-header h3 {
    margin: 0;
    color: var(--text-primary);
  }

  .close-button {
    background: none;
    border: none;
    font-size: 20px;
    cursor: pointer;
    color: var(--text-secondary);
    transition: color 0.15s ease;
    width: 30px;
    height: 30px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 50%;
  }

  .close-button:hover {
    color: var(--text-primary);
    background-color: rgba(0, 0, 0, 0.05);
  }

  form {
    padding: 24px;
  }

  .form-group {
    margin-bottom: 20px;
  }

  label {
    display: block;
    margin-bottom: 8px;
    color: var(--text-primary);
    font-weight: 500;
  }

  input {
    width: 100%;
    padding: 12px;
    border: 1px solid var(--border-color);
    border-radius: 8px;
    font-size: 14px;
    color: var(--text-primary);
    background-color: var(--bg-primary);
    transition: border-color 0.2s, box-shadow 0.2s;
  }

  input:focus {
    outline: none;
    border-color: var(--accent-color);
    box-shadow: 0 0 0 2px rgba(24, 144, 255, 0.1);
  }


  .form-actions {
    display: flex;
    justify-content: flex-end;
    gap: 12px;
    margin-top: 24px;
  }

  .submit-button {
    background-color: var(--accent-color);
    color: white;
    border: none;
    border-radius: 8px;
    padding: 12px 20px;
    cursor: pointer;
    font-weight: 600;
    transition: all 0.2s ease;
    min-width: 120px;
  }

  .submit-button:hover {
    background-color: var(--accent-hover, #1a91da);
    transform: translateY(-1px);
    box-shadow: 0 2px 5px rgba(0, 0, 0, 0.1);
  }

  .cancel-button {
    background-color: transparent;
    color: var(--text-secondary);
    border: 1px solid var(--border-color);
    border-radius: 8px;
    padding: 12px 20px;
    cursor: pointer;
    font-weight: 500;
    transition: all 0.2s ease;
  }

  .cancel-button:hover {
    background-color: var(--bg-secondary, #f5f5f5);
    color: var(--text-primary);
  }

  @media (max-width: 768px) {
    .header {
      flex-direction: column;
      align-items: flex-start;
      gap: 10px;
    }

    .add-button {
      width: 100%;
      justify-content: center;
    }

    .actions {
      flex-direction: column;
    }

    .action-button {
      width: 100%;
      justify-content: center;
      margin-bottom: 5px;
    }

    .form-actions {
      flex-direction: column-reverse;
    }

    .submit-button, .cancel-button {
      width: 100%;
    }
  }
</style>
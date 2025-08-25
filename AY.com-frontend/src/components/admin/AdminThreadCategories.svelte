<script lang="ts">
  import { onMount } from "svelte";
  import type { CategoryThread, User } from "../../lib/interface/interfaces";
  import Alert from "../Alert.svelte";
  import { threadCategories } from "../../lib/api/threadCategories";
  import { formatExactTimestamp } from "../../utils/helper";

  export let user: User;

  let categories: CategoryThread[] = [];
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
      const response = await threadCategories.getAllThreadsCategories();
      if(response.success){
        categories = response.data as CategoryThread[];
      }

    } catch (err) {
      error = "An error occurred while loading thread categories" + err;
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

  function openEditForm(category: CategoryThread) {
    isEditing = true;
    currentCategoryId = category.category_id;
    categoryName = category.name;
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
        const response = await threadCategories.updateCategory(currentCategoryId, categoryName);
        if (response.success) {
          success = response.message;
          categories = categories.map(c =>
            c.category_id === currentCategoryId
              ? { ...c, name: categoryName }
              : c
          );
        } else {
          error = response.message || "Failed to update thread category";
          return;
        }
      } else {
        const response = await threadCategories.createCategory(categoryName);
        if (response.success) {
          success = response.message;
          await loadCategories();
        } else {
          error = response.message || "Failed to create thread category";
          return;
        }
      }

      closeForm();
    } catch (err) {
      error = `An error occurred while ${isEditing ? "updating" : "creating"} the thread category` + err;
    }
  }

  async function handleDelete(category: CategoryThread) {
    try {
      if (!confirm(`Are you sure you want to delete the "${category.name}" category? This action cannot be undone.`)) {
        return;
      }

      error = "";
      success = "";

      const response = await threadCategories.deleteCategory(category.category_id);
      if (response.success) {
        success = response.message;
        categories = categories.filter(c => c.category_id !== category.category_id);
      } else {
        error = response.message;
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
      c.name.toLowerCase() === categoryName.toLowerCase() &&
      c.category_id !== currentCategoryId
    );

    if (duplicate) {
      error = `A category with the name "${categoryName}" already exists`;
      return false;
    }

    return true;
  }

</script>

<div class="admin-thread-categories">
  <div class="header">
    <h2>Thread Categories</h2>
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
      <p>No thread categories found</p>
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
              <td>{category.name}</td>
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
    <div class="modal-overlay" on:click={closeForm} role="button" tabindex="0" on:keydown={()=>{}}>
      <div class="modal-content" on:click|stopPropagation role="button" tabindex="0" on:keydown={()=>{}}>
        <div class="modal-header">
          <h3>{isEditing ? "Edit" : "Add"} Thread Category</h3>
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
  .admin-thread-categories {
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
    transition: all 0.3s ease;
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  }

  .add-button:hover {
    background-color: #0e8dd6;
    transform: translateY(-2px);
    box-shadow: 0 4px 8px rgba(0, 0, 0, 0.15);
  }

  .add-button:active {
    transform: translateY(0);
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.1);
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
    transition: all 0.3s ease;
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  }

  .add-button-centered:hover {
    background-color: #0e8dd6;
    transform: translateY(-2px);
    box-shadow: 0 4px 8px rgba(0, 0, 0, 0.15);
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

  .categories-table-container {
    width: 100%;
    overflow-x: auto;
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
    gap: 5px;
    flex-wrap: wrap;
  }

  .action-button {
    padding: 5px 10px;
    border: none;
    border-radius: 4px;
    font-size: 12px;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .action-button.edit {
    background-color: #e3f2fd;
    color: #1976d2;
  }

  .action-button.edit:hover {
    background-color: #bbdefb;
  }
  .action-button.delete {
    background-color: #ffebee;
    color: #d32f2f;
  }

  .action-button.delete:hover {
    background-color: #ffcdd2;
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
    border-radius: 8px;
    width: 90%;
    max-width: 500px;
    overflow: hidden;
  }

  .modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 15px 20px;
    border-bottom: 1px solid var(--border-color);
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
  }

  form {
    padding: 20px;
  }

  .form-group {
    margin-bottom: 15px;
  }

  label {
    display: block;
    margin-bottom: 5px;
    color: var(--text-primary);
    font-weight: 500;
  }

  input {
    width: 100%;
    padding: 10px;
    border: 1px solid var(--border-color);
    border-radius: 4px;
    font-size: 14px;
    color: var(--text-primary);
    background-color: var(--bg-primary);
  }

  .form-actions {
    display: flex;
    justify-content: flex-end;
    gap: 10px;
    margin-top: 20px;
  }

  .submit-button {
    background-color: var(--accent-color);
    color: white;
    border: none;
    border-radius: 4px;
    padding: 10px 15px;
    cursor: pointer;
    font-weight: 500;
  }

  .cancel-button {
    background-color: transparent;
    color: var(--text-secondary);
    border: 1px solid var(--border-color);
    border-radius: 4px;
    padding: 10px 15px;
    cursor: pointer;
  }

  @media (max-width: 768px) {
    .header {
      flex-direction: column;
      align-items: flex-start;
      gap: 10px;
    }

    .actions {
      flex-direction: column;
    }

    .action-button {
      width: 100%;
      margin-bottom: 5px;
    }
  }
</style>
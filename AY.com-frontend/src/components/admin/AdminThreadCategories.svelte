<script lang="ts">
  import { onMount } from "svelte";
  import type { CategoryThread, User } from "../../lib/interface/interfaces";
  import CategoryEditor from "./CategoryEditor.svelte";
  import { threadCategories } from "../../lib/api/threadCategories";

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
        categories = (response.data || []) as CategoryThread[];
      } else {
        error = "Failed to load thread categories: " + response.message;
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

<CategoryEditor
  title="Thread categories"
  items={categories.map(c => ({ id: c.category_id, name: c.name, created_at: c.created_at }))}
  {isLoading}
  {error}
  {success}
  {showForm}
  {isEditing}
  bind:categoryName
  onCreate={openCreateForm}
  onEdit={(id) => openEditForm(categories.find(c => c.category_id === id)!)}
  onDelete={(id) => handleDelete(categories.find(c => c.category_id === id)!)}
  onSubmit={handleSubmit}
  onClose={closeForm}
  onRetry={loadCategories}
/>

<script lang="ts">
  import { onMount } from "svelte";
  import type { Category } from "../../lib/interface/interfaces";
  import CategoryEditor from "./CategoryEditor.svelte";
  import { community } from "../../lib/api/community";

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
        categories = (response.data.categories || []) as Category[];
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

<CategoryEditor
  title="Community categories"
  items={categories.map(c => ({ id: c.category_id, name: c.category_name, created_at: c.created_at }))}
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

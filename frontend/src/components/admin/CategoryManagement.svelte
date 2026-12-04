<script lang="ts">
  import { onMount } from "svelte";
  interface Category {
    id: string;
    name: string;
    description: string;
    itemCount?: number;
  }

  let threadCategories: Category[] = [];
  let communityCategories: Category[] = [];
  let activeTab = "threads";
  let isLoading = false;
  let editingCategory: Category | null = null;
  let newCategory = { name: "", description: "" };
  let showCreateForm = false;

  onMount(() => {
    loadCategories();
  });
  async function loadCategories() {
    isLoading = true;
    try {
      const token = localStorage.getItem("accessToken");
      const headers = {
        Authorization: `Bearer ${token}`,
        Accept: "application/json",
      };

      const [threadRes, communityRes] = await Promise.all([
        fetch("http://localhost:8000/api/admin/categories/threads", {
          headers,
        }),
        fetch("http://localhost:8000/api/admin/categories/communities", {
          headers,
        }),
      ]);
      if (threadRes.ok) {
        const data = await threadRes.json();
        if (data.status === "success") {
          threadCategories = data.data.categories || [];
        }
      }

      if (communityRes.ok) {
        const data = await communityRes.json();
        if (data.status === "success") {
          communityCategories = data.data.categories || [];
        }
      }
    } catch {
      isLoading = false;
    } finally {
      isLoading = false;
    }
  }
  async function createCategory() {
    if (!newCategory.name.trim()) {
      alert("Category name is required");
      return;
    }

    try {
      const token = localStorage.getItem("accessToken");
      const endpoint =
        activeTab === "threads"
          ? "http://localhost:8000/api/admin/categories/threads"
          : "http://localhost:8000/api/admin/categories/communities";

      const response = await fetch(endpoint, {
        method: "POST",
        headers: {
          Authorization: `Bearer ${token}`,
          Accept: "application/json",
          "Content-Type": "application/json",
        },
        body: JSON.stringify(newCategory),
      });

      if (response.ok) {
        const data = await response.json();
        if (data.status === "success") {
          if (activeTab === "threads") {
            threadCategories = [...threadCategories, data.data.category];
          } else {
            communityCategories = [...communityCategories, data.data.category];
          }
          newCategory = { name: "", description: "" };
          showCreateForm = false;
        }
      } else {
        alert("Failed to create category");
      }
    } catch {
      alert("Error creating category");
    }
  }
  async function updateCategory(
    categoryId: string,
    updatedData: { name: string; description: string }
  ) {
    try {
      const token = localStorage.getItem("accessToken");
      const endpoint =
        activeTab === "threads"
          ? `http://localhost:8000/api/admin/categories/threads/${categoryId}`
          : `http://localhost:8000/api/admin/categories/communities/${categoryId}`;

      const response = await fetch(endpoint, {
        method: "PUT",
        headers: {
          Authorization: `Bearer ${token}`,
          Accept: "application/json",
          "Content-Type": "application/json",
        },
        body: JSON.stringify(updatedData),
      });

      if (response.ok) {
        const data = await response.json();
        if (data.status === "success") {
          if (activeTab === "threads") {
            threadCategories = threadCategories.map((cat) =>
              cat.id === categoryId ? data.data.category : cat
            );
          } else {
            communityCategories = communityCategories.map((cat) =>
              cat.id === categoryId ? data.data.category : cat
            );
          }
          editingCategory = null;
        }
      } else {
        alert("Failed to update category");
      }
    } catch {
      alert("Error updating category");
    }
  }
  async function deleteCategory(categoryId: string) {
    if (
      !confirm(
        "Are you sure you want to delete this category? This action cannot be undone."
      )
    ) {
      return;
    }

    try {
      const token = localStorage.getItem("accessToken");
      const endpoint =
        activeTab === "threads"
          ? `http://localhost:8000/api/admin/categories/threads/${categoryId}`
          : `http://localhost:8000/api/admin/categories/communities/${categoryId}`;

      const response = await fetch(endpoint, {
        method: "DELETE",
        headers: {
          Authorization: `Bearer ${token}`,
          Accept: "application/json",
        },
      });

      if (response.ok) {
        const data = await response.json();
        if (data.status === "success") {
          if (activeTab === "threads") {
            threadCategories = threadCategories.filter(
              (cat) => cat.id !== categoryId
            );
          } else {
            communityCategories = communityCategories.filter(
              (cat) => cat.id !== categoryId
            );
          }
        }
      } else {
        alert("Failed to delete category");
      }
    } catch {
      alert("Error deleting category");
    }
  }

  function startEditing(category: Category) {
    editingCategory = { ...category };
  }

  function cancelEditing() {
    editingCategory = null;
  }
  function saveEdit() {
    if (editingCategory && editingCategory.name.trim()) {
      updateCategory(editingCategory.id, {
        name: editingCategory.name,
        description: editingCategory.description,
      });
    }
  }

  $: currentCategories =
    activeTab === "threads" ? threadCategories : communityCategories;
</script>

<div class="category-management">
  <div class="header">
    <h2>Category Management</h2>
    <button
      type="button"
      class="btn create"
      on:click={() => (showCreateForm = !showCreateForm)}
    >
      {showCreateForm ? "Cancel" : "Create Category"}
    </button>
  </div>

  <div class="tabs">
    <button
      type="button"
      class="tab"
      class:active={activeTab === "threads"}
      on:click={() => (activeTab = "threads")}
    >
      Thread Categories ({threadCategories.length})
    </button>
    <button
      type="button"
      class="tab"
      class:active={activeTab === "communities"}
      on:click={() => (activeTab = "communities")}
    >
      Community Categories ({communityCategories.length})
    </button>
  </div>

  {#if showCreateForm}
    <div class="create-form">
      <h3>
        Create New {activeTab === "threads" ? "Thread" : "Community"} Category
      </h3>
      <div class="form-grid">
        <div class="form-group">
          <label for="name">Category Name *</label>
          <input
            id="name"
            type="text"
            bind:value={newCategory.name}
            placeholder="Enter category name"
            required
          />
        </div>

        <div class="form-group full-width">
          <label for="description">Description</label>
          <textarea
            id="description"
            bind:value={newCategory.description}
            placeholder="Enter category description (optional)"
            rows="3"
          ></textarea>
        </div>
      </div>

      <div class="form-actions">
        <button type="button" class="btn create" on:click={createCategory}
          >Create Category</button
        >
        <button
          type="button"
          class="btn cancel"
          on:click={() => (showCreateForm = false)}>Cancel</button
        >
      </div>
    </div>
  {/if}

  {#if isLoading}
    <div class="loading">Loading categories...</div>
  {:else}
    <div class="categories-grid">
      {#each currentCategories as category (category.id)}
        <div class="category-card">
          {#if editingCategory && editingCategory.id === category.id}
            <div class="edit-form">
              <div class="form-group">
                <label for="edit-category-name">Name</label>
                <input
                  id="edit-category-name"
                  type="text"
                  bind:value={editingCategory.name}
                  placeholder="Category name"
                />
              </div>

              <div class="form-group">
                <label for="edit-category-description">Description</label>
                <textarea
                  id="edit-category-description"
                  bind:value={editingCategory.description}
                  placeholder="Category description"
                  rows="2"
                ></textarea>
              </div>

              <div class="edit-actions">
                <button type="button" class="btn save" on:click={saveEdit}
                  >Save</button
                >
                <button
                  type="button"
                  class="btn cancel"
                  on:click={cancelEditing}>Cancel</button
                >
              </div>
            </div>
          {:else}
            <div class="category-header">
              <div class="category-info">
                <h3>{category.name}</h3>
                {#if category.description}
                  <p class="category-description">{category.description}</p>
                {/if}
              </div>
            </div>

            <div class="category-stats">
              <div class="stat">
                <span class="stat-label">Items:</span>
                <span class="stat-value">{category.itemCount || 0}</span>
              </div>
            </div>

            <div class="category-actions">
              <button
                type="button"
                class="btn edit"
                on:click={() => startEditing(category)}
              >
                Edit
              </button>
              <button
                type="button"
                class="btn delete"
                on:click={() => deleteCategory(category.id)}
              >
                Delete
              </button>
            </div>
          {/if}
        </div>
      {/each}

      {#if currentCategories.length === 0}
        <div class="no-data">
          No {activeTab === "threads" ? "thread" : "community"} categories found.
          <button
            type="button"
            class="btn create inline"
            on:click={() => (showCreateForm = true)}
          >
            Create the first one
          </button>
        </div>
      {/if}
    </div>
  {/if}
</div>

<style>
  .category-management {
    background: white;
    border-radius: 12px;
    padding: 1.5rem;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  }

  .header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 1.5rem;
  }

  .header h2 {
    margin: 0;
    color: #1e293b;
    font-size: 1.5rem;
  }

  .tabs {
    display: flex;
    gap: 0.5rem;
    margin-bottom: 1.5rem;
    border-bottom: 1px solid #e2e8f0;
  }

  .tab {
    padding: 0.75rem 1rem;
    background: none;
    border: none;
    border-bottom: 2px solid transparent;
    cursor: pointer;
    font-size: 0.9rem;
    color: #64748b;
    transition: all 0.2s;
  }

  .tab:hover {
    color: #1e293b;
  }

  .tab.active {
    color: #3b82f6;
    border-bottom-color: #3b82f6;
  }

  .create-form {
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 1.5rem;
    margin-bottom: 1.5rem;
  }

  .create-form h3 {
    margin: 0 0 1rem 0;
    color: #374151;
  }

  .form-grid {
    display: grid;
    grid-template-columns: 1fr auto;
    gap: 1rem;
    align-items: end;
  }

  .form-group {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .form-group.full-width {
    grid-column: 1 / -1;
  }

  .form-group label {
    font-weight: 600;
    color: #374151;
    font-size: 0.9rem;
  }

  .form-group input,
  .form-group textarea {
    padding: 0.75rem;
    border: 1px solid #e2e8f0;
    border-radius: 6px;
    font-size: 0.9rem;
  }

  .form-group input:focus,
  .form-group textarea:focus {
    outline: none;
    border-color: #3b82f6;
    box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.1);
  }

  .form-actions {
    display: flex;
    gap: 0.75rem;
    margin-top: 1rem;
  }

  .loading {
    text-align: center;
    padding: 2rem;
    color: #64748b;
  }

  .categories-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
    gap: 1rem;
  }

  .category-card {
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 1.5rem;
    transition: all 0.2s;
  }

  .category-card:hover {
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  }

  .category-header {
    display: flex;
    gap: 1rem;
    margin-bottom: 1rem;
  }

  .category-info h3 {
    margin: 0 0 0.5rem 0;
    color: #1e293b;
    font-size: 1.1rem;
  }

  .category-description {
    margin: 0;
    color: #64748b;
    font-size: 0.9rem;
    line-height: 1.4;
  }

  .category-stats {
    display: flex;
    gap: 1rem;
    margin-bottom: 1rem;
    padding: 1rem;
    background: #f8fafc;
    border-radius: 8px;
  }

  .stat {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
  }

  .stat-label {
    font-size: 0.8rem;
    color: #64748b;
    font-weight: 600;
  }

  .stat-value {
    color: #1e293b;
    font-weight: 500;
  }

  .category-actions {
    display: flex;
    gap: 0.5rem;
  }

  .edit-form {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .edit-actions {
    display: flex;
    gap: 0.5rem;
  }

  .btn {
    padding: 0.5rem 1rem;
    border: none;
    border-radius: 6px;
    font-size: 0.9rem;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s;
  }

  .btn.create {
    background: #dcfce7;
    color: #166534;
  }

  .btn.create:hover {
    background: #bbf7d0;
  }

  .btn.edit {
    background: #eff6ff;
    color: #1d4ed8;
  }

  .btn.edit:hover {
    background: #dbeafe;
  }

  .btn.delete {
    background: #fee2e2;
    color: #991b1b;
  }

  .btn.delete:hover {
    background: #fecaca;
  }

  .btn.save {
    background: #dcfce7;
    color: #166534;
  }

  .btn.save:hover {
    background: #bbf7d0;
  }

  .btn.cancel {
    background: #f1f5f9;
    color: #475569;
  }

  .btn.cancel:hover {
    background: #e2e8f0;
  }

  .btn.inline {
    display: inline;
    padding: 0.25rem 0.5rem;
    font-size: 0.8rem;
  }

  .no-data {
    grid-column: 1 / -1;
    text-align: center;
    padding: 2rem;
    color: #64748b;
  }

  @media (max-width: 768px) {
    .header {
      flex-direction: column;
      align-items: flex-start;
      gap: 1rem;
    }

    .form-grid {
      grid-template-columns: 1fr;
    }

    .categories-grid {
      grid-template-columns: 1fr;
    }

    .category-stats {
      flex-direction: column;
    }
  }
</style>

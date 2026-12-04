<script lang="ts">
  import { createCommunity } from "../../services/communityApi";
  import { getCategories, type Category } from "../../services/categoryApi";
  import { uploadFile } from "../../lib/utils/uploadFile";
  import type { CreateCommunityRequest } from "../../types/community";
  import { onMount, createEventDispatcher } from "svelte";

  const dispatch = createEventDispatcher();

  export let onsuccess: ((event: CustomEvent<never>) => void) | undefined =
    undefined;
  export let oncancel: (() => void) | undefined = undefined;

  const formData: CreateCommunityRequest = {
    name: "",
    description: "",
    icon: "",
    banner: "",
    categories: [],
    rules: ["Be respectful to all members"],
  };
  let loading = false;
  let error = "";
  let currentStep = 1;
  const totalSteps = 3;
  const steps = Array.from({ length: totalSteps }, (_, i) => i);

  let iconPreview = "";
  let bannerPreview = "";
  let newRule = "";
  let categories: Category[] = [];
  let categoriesLoading = true;
  onMount(async () => {
    try {
      console.log("🚀 CreateCommunityForm: Starting to load categories...");
      categoriesLoading = true;
      categories = await getCategories();
      console.log("📋 CreateCommunityForm: Categories loaded:", categories);
      console.log(
        "📊 CreateCommunityForm: Categories count:",
        categories.length
      );

      if (categories.length === 0) {
        console.log("⚠️ CreateCommunityForm: No categories from backend");
        error = "No categories available from server.";
      } else {
        console.log(
          "✅ CreateCommunityForm: Successfully loaded categories from backend"
        );
        error = ""; // Clear any previous errors
      }
    } catch (err) {
      console.error("❌ CreateCommunityForm: Error loading categories:", err);
      if (err instanceof Error) {
        error = `Failed to load categories: ${err.message}`;
      } else {
        error = "Cannot connect to server.";
      }
      categories = []; // No fallback, let user know there's an issue
    } finally {
      categoriesLoading = false;
    }
  });
  async function handleIconChange(event: Event) {
    const target = event.target as HTMLInputElement;
    const file = target.files?.[0];
    if (file) {
      const reader = new FileReader();
      reader.onload = (e) => {
        iconPreview = e.target?.result as string;
      };
      reader.readAsDataURL(file);
      try {
        const uploadedUrl = await uploadFile(
          file,
          "tpa-web-vm/community-icons"
        );
        if (uploadedUrl) {
          formData.icon = uploadedUrl;
        } else {
          throw new Error("Failed to upload icon");
        }
      } catch {
        error = "Failed to upload icon. Please try again.";
        iconPreview = "";
      }
    }
  }
  async function handleBannerChange(event: Event) {
    const target = event.target as HTMLInputElement;
    const file = target.files?.[0];
    if (file) {
      const reader = new FileReader();
      reader.onload = (e) => {
        bannerPreview = e.target?.result as string;
      };
      reader.readAsDataURL(file);
      try {
        const uploadedUrl = await uploadFile(
          file,
          "tpa-web-vm/community-banners"
        );
        if (uploadedUrl) {
          formData.banner = uploadedUrl;
        } else {
          throw new Error("Failed to upload banner");
        }
      } catch {
        error = "Failed to upload banner. Please try again.";
        bannerPreview = "";
      }
    }
  }
  function toggleCategory(categoryId: string) {
    if (formData.categories.includes(categoryId)) {
      formData.categories = formData.categories.filter((c) => c !== categoryId);
    } else {
      formData.categories = [...formData.categories, categoryId];
    }
  }

  function addRule() {
    if (newRule.trim()) {
      formData.rules = [...formData.rules, newRule.trim()];
      newRule = "";
    }
  }
  function removeRule(index: number) {
    formData.rules = formData.rules.filter((_, i) => i !== index);
  }

  function nextStep() {
    if (currentStep < totalSteps) {
      currentStep++;
    }
  }

  function prevStep() {
    if (currentStep > 1) {
      currentStep--;
    }
  }
  function isStepValid(step: number): boolean {
    switch (step) {
      case 1:
        return (
          formData.name.trim().length >= 3 &&
          formData.description.trim().length >= 10 &&
          formData.icon !== "" &&
          formData.banner !== ""
        );
      case 2:
        return formData.categories.length > 0;
      case 3:
        return formData.rules.length > 0;
      default:
        return false;
    }
  }
  async function handleSubmit() {
    if (!isStepValid(1) || !isStepValid(2) || !isStepValid(3)) {
      error = "Please fill in all required fields";
      return;
    }

    loading = true;
    error = "";
    try {
      await createCommunity(formData);

      // Dispatch created event to close modal
      dispatch("created");

      // Call legacy callback if provided
      onsuccess?.(new CustomEvent("success"));
    } catch (err) {
      error = err instanceof Error ? err.message : "Failed to create community";
    } finally {
      loading = false;
    }
  }

  function handleCancel() {
    // Dispatch cancel event to close modal
    dispatch("cancel");

    // Call legacy callback if provided
    oncancel?.();
  }
</script>

<div class="create-community-form">
  <div class="form-header">
    <h2>Create a Community</h2>
    <p>Build a space for people with shared interests</p>

    <div class="progress-bar">
      {#each steps as i (i)}
        <div
          class="progress-step"
          class:active={i + 1 <= currentStep}
          class:current={i + 1 === currentStep}
        >
          <span class="step-number">{i + 1}</span>
          <span class="step-label">
            {i === 0 ? "Basic Info" : i === 1 ? "Categories" : "Rules"}
          </span>
        </div>
      {/each}
    </div>
  </div>

  <form on:submit|preventDefault={handleSubmit}>
    <!-- Step 1: Basic Information -->
    {#if currentStep === 1}
      <div class="form-step">
        <h3>Basic Information</h3>

        <div class="form-group">
          <label for="name">Community Name *</label>
          <input
            id="name"
            type="text"
            bind:value={formData.name}
            placeholder="Enter community name"
            required
            minlength="3"
            maxlength="50"
          />
          <small class="help-text">
            {formData.name.length}/50 characters (minimum 3)
          </small>
        </div>

        <div class="form-group">
          <label for="description">Description *</label>
          <textarea
            id="description"
            bind:value={formData.description}
            placeholder="Describe what your community is about..."
            required
            minlength="10"
            maxlength="500"
            rows="4"
          ></textarea>
          <small class="help-text">
            {formData.description.length}/500 characters (minimum 10)
          </small>
        </div>

        <div class="form-group">
          <label for="icon">Community Icon</label>
          <div class="file-upload">
            <input
              id="icon"
              type="file"
              accept="image/*"
              on:change={handleIconChange}
            />
            {#if iconPreview}
              <div class="image-preview">
                <img src={iconPreview} alt="Icon preview" />
              </div>
            {/if}
          </div>
        </div>

        <div class="form-group">
          <label for="banner">Community Banner</label>
          <div class="file-upload">
            <input
              id="banner"
              type="file"
              accept="image/*"
              on:change={handleBannerChange}
            />
            {#if bannerPreview}
              <div class="banner-preview">
                <img src={bannerPreview} alt="Banner preview" />
              </div>
            {/if}
          </div>
        </div>
      </div>
    {/if}

    <!-- Step 2: Categories -->
    {#if currentStep === 2}
      <div class="form-step">
        <h3>Choose Categories</h3>
        <p class="step-description">
          Select categories that best describe your community (choose at least
          one)
        </p>
        <div class="categories-grid">
          {#if categoriesLoading}
            <div class="loading-categories">
              <div class="spinner"></div>
              <p>Loading categories...</p>
            </div>
          {:else if categories.length === 0}
            <div class="no-categories">
              <p>No categories available. Please try again later.</p>
            </div>
          {:else}
            {#each categories as category (category.id)}
              <button
                type="button"
                class="category-option"
                class:selected={formData.categories.includes(category.id)}
                on:click={() => toggleCategory(category.id)}
                title={category.description}
              >
                {category.name}
              </button>
            {/each}
          {/if}
        </div>
        <div class="selected-summary">
          Selected: {formData.categories.length} categories
          {#if formData.categories.length > 0}
            <div class="selected-list">
              {#each formData.categories as categoryId (categoryId)}
                {@const categoryName =
                  categories.find((c) => c.id === categoryId)?.name ||
                  categoryId}
                <span class="selected-tag">
                  {categoryName}
                  <button
                    type="button"
                    on:click={() => toggleCategory(categoryId)}>×</button
                  >
                </span>
              {/each}
            </div>
          {/if}
        </div>
      </div>
    {/if}

    <!-- Step 3: Rules -->
    {#if currentStep === 3}
      <div class="form-step">
        <h3>Community Rules</h3>
        <p class="step-description">
          Set guidelines to help maintain a positive environment
        </p>

        <div class="rules-section">
          <div class="existing-rules">
            {#each formData.rules as rule, index (index)}
              <div class="rule-item">
                <span class="rule-number">{index + 1}.</span>
                <span class="rule-text">{rule}</span>
                {#if formData.rules.length > 1}
                  <button
                    type="button"
                    class="remove-rule"
                    on:click={() => removeRule(index)}
                  >
                    ×
                  </button>
                {/if}
              </div>
            {/each}
          </div>

          <div class="add-rule">
            <input
              type="text"
              bind:value={newRule}
              placeholder="Add a new rule..."
              on:keypress={(e) => e.key === "Enter" && addRule()}
            />
            <button type="button" on:click={addRule} disabled={!newRule.trim()}>
              Add Rule
            </button>
          </div>
        </div>
      </div>
    {/if}

    <!-- Error Message -->
    {#if error}
      <div class="error-message">
        {error}
      </div>
    {/if}

    <!-- Form Actions -->
    <div class="form-actions">
      <button type="button" class="cancel-btn" on:click={handleCancel}>
        Cancel
      </button>

      {#if currentStep > 1}
        <button type="button" class="prev-btn" on:click={prevStep}>
          Previous
        </button>
      {/if}

      {#if currentStep < totalSteps}
        <button
          type="button"
          class="next-btn"
          on:click={nextStep}
          disabled={!isStepValid(currentStep)}
        >
          Next
        </button>
      {:else}
        <button
          type="submit"
          class="submit-btn"
          disabled={loading ||
            !isStepValid(1) ||
            !isStepValid(2) ||
            !isStepValid(3)}
        >
          {loading ? "Creating..." : "Create Community"}
        </button>
      {/if}
    </div>
  </form>
</div>

<style>
  .create-community-form {
    max-width: 600px;
    margin: 0 auto;
    background: white;
    border-radius: 16px;
    padding: 24px;
    border: 1px solid rgb(239, 243, 244);
  }

  .form-header {
    text-align: center;
    margin-bottom: 32px;
  }

  .form-header h2 {
    margin: 0 0 8px 0;
    font-size: 24px;
    font-weight: 800;
    color: rgb(15, 20, 25);
  }

  .form-header p {
    margin: 0 0 24px 0;
    color: rgb(83, 100, 113);
    font-size: 15px;
  }

  .progress-bar {
    display: flex;
    justify-content: center;
    gap: 40px;
    margin-bottom: 8px;
  }

  .progress-step {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
  }

  .step-number {
    width: 32px;
    height: 32px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: 700;
    font-size: 14px;
    border: 2px solid rgb(207, 217, 222);
    color: rgb(83, 100, 113);
    background: white;
    transition: all 0.2s;
  }

  .progress-step.active .step-number {
    background: rgb(29, 155, 240);
    color: white;
    border-color: rgb(29, 155, 240);
  }

  .progress-step.current .step-number {
    background: rgb(29, 155, 240);
    color: white;
    border-color: rgb(29, 155, 240);
    box-shadow: 0 0 0 4px rgba(29, 155, 240, 0.2);
  }

  .step-label {
    font-size: 12px;
    color: rgb(83, 100, 113);
    font-weight: 500;
  }

  .progress-step.active .step-label {
    color: rgb(15, 20, 25);
  }

  .form-step h3 {
    margin: 0 0 8px 0;
    font-size: 20px;
    font-weight: 700;
    color: rgb(15, 20, 25);
  }

  .step-description {
    margin: 0 0 24px 0;
    color: rgb(83, 100, 113);
    font-size: 15px;
  }

  .form-group {
    margin-bottom: 24px;
  }

  .form-group label {
    display: block;
    margin-bottom: 8px;
    font-weight: 600;
    color: rgb(15, 20, 25);
    font-size: 15px;
  }

  .form-group input,
  .form-group textarea {
    width: 100%;
    padding: 12px;
    border: 1px solid rgb(207, 217, 222);
    border-radius: 8px;
    font-size: 15px;
    transition: border-color 0.2s;
  }

  .form-group input:focus,
  .form-group textarea:focus {
    outline: none;
    border-color: rgb(29, 155, 240);
    box-shadow: 0 0 0 2px rgba(29, 155, 240, 0.2);
  }

  .help-text {
    display: block;
    margin-top: 4px;
    font-size: 13px;
    color: rgb(83, 100, 113);
  }

  .file-upload input {
    margin-bottom: 12px;
  }

  .image-preview img {
    width: 64px;
    height: 64px;
    object-fit: cover;
    border-radius: 8px;
    border: 1px solid rgb(207, 217, 222);
  }

  .banner-preview img {
    width: 100%;
    height: 120px;
    object-fit: cover;
    border-radius: 8px;
    border: 1px solid rgb(207, 217, 222);
  }

  .categories-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
    gap: 12px;
    margin-bottom: 24px;
  }

  .category-option {
    padding: 12px 16px;
    border: 1px solid rgb(207, 217, 222);
    border-radius: 8px;
    background: white;
    color: rgb(15, 20, 25);
    font-size: 14px;
    cursor: pointer;
    transition: all 0.2s;
    text-align: center;
  }

  .category-option:hover {
    background: rgb(247, 249, 249);
  }

  .category-option.selected {
    background: rgb(29, 155, 240);
    color: white;
    border-color: rgb(29, 155, 240);
  }

  .selected-summary {
    font-size: 14px;
    color: rgb(83, 100, 113);
  }

  .selected-list {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 8px;
  }

  .selected-tag {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 4px 8px;
    background: rgb(29, 155, 240);
    color: white;
    border-radius: 12px;
    font-size: 12px;
  }

  .selected-tag button {
    background: none;
    border: none;
    color: white;
    cursor: pointer;
    font-size: 16px;
    line-height: 1;
    padding: 0;
    width: 16px;
    height: 16px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .rules-section {
    margin-bottom: 24px;
  }

  .existing-rules {
    margin-bottom: 16px;
  }

  .rule-item {
    display: flex;
    align-items: flex-start;
    gap: 8px;
    padding: 12px;
    border: 1px solid rgb(239, 243, 244);
    border-radius: 8px;
    margin-bottom: 8px;
  }

  .rule-number {
    font-weight: 600;
    color: rgb(29, 155, 240);
    min-width: 20px;
  }

  .rule-text {
    flex: 1;
    color: rgb(15, 20, 25);
  }

  .remove-rule {
    background: none;
    border: none;
    color: rgb(244, 33, 46);
    cursor: pointer;
    font-size: 18px;
    line-height: 1;
    padding: 0;
    width: 20px;
    height: 20px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .add-rule {
    display: flex;
    gap: 8px;
  }

  .add-rule input {
    flex: 1;
  }

  .add-rule button {
    padding: 12px 16px;
    background: rgb(29, 155, 240);
    color: white;
    border: none;
    border-radius: 8px;
    cursor: pointer;
    font-weight: 600;
  }

  .add-rule button:disabled {
    background: rgb(207, 217, 222);
    cursor: not-allowed;
  }

  .error-message {
    background: rgb(254, 242, 242);
    color: rgb(244, 33, 46);
    padding: 12px;
    border-radius: 8px;
    margin-bottom: 24px;
    border: 1px solid rgb(254, 202, 202);
  }

  .form-actions {
    display: flex;
    gap: 12px;
    justify-content: flex-end;
    margin-top: 32px;
  }

  .form-actions button {
    padding: 12px 24px;
    border-radius: 9999px;
    font-weight: 700;
    font-size: 15px;
    cursor: pointer;
    transition: all 0.2s;
  }

  .cancel-btn {
    background: white;
    color: rgb(15, 20, 25);
    border: 1px solid rgb(207, 217, 222);
  }

  .cancel-btn:hover {
    background: rgb(247, 249, 249);
  }

  .prev-btn {
    background: white;
    color: rgb(29, 155, 240);
    border: 1px solid rgb(29, 155, 240);
  }

  .prev-btn:hover {
    background: rgba(29, 155, 240, 0.1);
  }

  .next-btn,
  .submit-btn {
    background: rgb(29, 155, 240);
    color: white;
    border: none;
  }

  .next-btn:hover,
  .submit-btn:hover {
    background: rgb(26, 140, 216);
  }

  .next-btn:disabled,
  .submit-btn:disabled {
    background: rgb(207, 217, 222);
    cursor: not-allowed;
  }
  @media (max-width: 768px) {
    .create-community-form {
      padding: 16px;
      margin: 0;
    }

    .progress-bar {
      gap: 20px;
      margin-bottom: 20px;
    }

    .form-group label {
      font-size: 14px;
    }

    .form-group input,
    .form-group textarea {
      font-size: 16px; /* Prevents zoom on iOS */
    }

    .categories-grid {
      grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
      gap: 8px;
    }

    .form-actions {
      flex-direction: column-reverse;
      gap: 8px;
    }

    .form-actions button {
      width: 100%;
      padding: 14px 24px;
      font-size: 16px;
    }

    .add-rule {
      flex-direction: column;
      gap: 12px;
    }

    .add-rule input {
      font-size: 16px;
    }

    .add-rule button {
      width: 100%;
      padding: 12px 16px;
    }
  }
  @media (max-width: 480px) {
    .create-community-form {
      padding: 12px;
    }

    .progress-bar {
      gap: 15px;
    }

    .categories-grid {
      grid-template-columns: repeat(2, 1fr);
      gap: 6px;
    }

    .rule-item {
      padding: 12px;
      gap: 8px;
    }
  }

  .loading-categories,
  .no-categories {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 40px 20px;
    text-align: center;
    color: var(--text-secondary);
  }

  .spinner {
    width: 24px;
    height: 24px;
    border: 2px solid var(--border-color);
    border-top: 2px solid var(--accent-primary);
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin-bottom: 12px;
  }

  @keyframes spin {
    from {
      transform: rotate(0deg);
    }
    to {
      transform: rotate(360deg);
    }
  }
</style>

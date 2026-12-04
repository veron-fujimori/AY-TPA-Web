<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import type { SearchFilters } from "../../types/explore";

  export let filters: SearchFilters;
  export let availableCategories: string[] = [];

  const dispatch = createEventDispatcher<{
    change: { filters: SearchFilters };
  }>();

  function toggleCategoryFilter(category: string) {
    if (filters.categories.includes(category)) {
      filters.categories = filters.categories.filter((c) => c !== category);
    } else {
      filters.categories = [...filters.categories, category];
    }
    dispatch("change", { filters });
  }

  function handlePeopleFilterChange(event: Event) {
    const target = event.target as HTMLSelectElement;
    filters.people = target.value as "following" | "verified" | "everyone";
    dispatch("change", { filters });
  }
</script>

<div class="filters-section">
  <!-- People Filter -->
  <div class="filter-group">
    <label class="filter-label" for="people-filter">People</label>
    <select
      id="people-filter"
      class="filter-select"
      bind:value={filters.people}
      on:change={handlePeopleFilterChange}
    >
      <option value="everyone">Everyone</option>
      <option value="following">People you follow</option>
      <option value="verified">Verified accounts only</option>
    </select>
  </div>

  <div class="filter-group">
    <span class="filter-label">Categories</span>
    <div class="categories-filter">
      {#each availableCategories as category (category)}
        <button
          type="button"
          class="category-tag"
          class:active={filters.categories.includes(category)}
          on:click={() => toggleCategoryFilter(category)}
        >
          {category}
        </button>
      {/each}
    </div>
  </div>
</div>

<style>
  .filters-section {
    display: flex;
    flex-direction: column;
    gap: 16px;
    margin-bottom: 24px;
    padding: 16px;
    background: var(--background-secondary);
    border-radius: 8px;
  }

  .filter-group {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .filter-label {
    font-weight: 600;
    color: var(--text-primary);
  }

  .filter-select {
    padding: 8px 12px;
    border: 1px solid var(--border-color);
    border-radius: 4px;
    background: var(--background-primary);
    color: var(--text-primary);
    font-size: 14px;
  }

  .categories-filter {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .category-tag {
    padding: 6px 12px;
    border: 1px solid var(--border-color);
    border-radius: 16px;
    background: var(--background-primary);
    color: var(--text-primary);
    font-size: 14px;
    cursor: pointer;
    transition: all 0.2s;
  }

  .category-tag.active {
    background: var(--accent-color);
    color: white;
    border-color: var(--accent-color);
  }

  .category-tag:hover:not(.active) {
    background: var(--background-hover);
  }

  @media (min-width: 768px) {
    .filters-section {
      flex-direction: row;
      align-items: flex-start;
    }

    .filter-group {
      flex: 1;
    }
  }
</style>

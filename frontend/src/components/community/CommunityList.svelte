<script lang="ts">
  import { onMount } from "svelte";
  import {
    getJoinedCommunities,
    getPendingJoinRequests,
    getAvailableCommunities,
    searchCommunities,
    requestToJoinCommunity,
  } from "../../services/communityApi";
  import { getCategories, type Category } from "../../services/categoryApi";
  import type {
    Community,
    PaginationOption,
    CommunityListResponse,
  } from "../../types/community";
  import { PAGINATION_OPTIONS } from "../../types/community";
  import CommunityCard from "./CommunityCard.svelte";
  import PendingCommunityCard from "./PendingCommunityCard.svelte";
  import Pagination from "../common/Pagination.svelte";
  import LoadingSpinner from "../common/LoadingSpinner.svelte";
  import SearchBar from "../common/SearchBar.svelte";
  export let activeTab: "joined" | "pending" | "available" = "joined";
  let communities: Community[] = [];
  let loading = false;
  let error = "";
  let currentPage = 1;
  let totalPages = 1;
  let total = 0;
  let limit: PaginationOption = 25;

  let searchQuery = "";
  let selectedCategories: string[] = [];
  let showFilters = false;
  let previousActiveTab = activeTab;
  let categories: Category[] = [];

  async function loadCategories() {
    try {
      categories = await getCategories();
    } catch {
      // Categories loading failed, but we can continue without them
    }
  }

  $: {
    if (activeTab !== previousActiveTab) {
      if (activeTab === "joined" && !limit) limit = 25;
      else if (activeTab === "pending" && !limit) limit = 30;
      else if (activeTab === "available" && !limit) limit = 35;
    }
  }
  $: if (activeTab !== previousActiveTab) {
    previousActiveTab = activeTab;
    loadCommunities();
  }
  async function loadCommunities() {
    loading = true;
    error = "";
    try {
      let response: CommunityListResponse;
      if (activeTab === "joined") {
        response = await getJoinedCommunities(currentPage, limit);
      } else if (activeTab === "pending") {
        response = await getPendingJoinRequests(currentPage, limit);
      } else {
        if (searchQuery || selectedCategories.length > 0) {
          response = await searchCommunities({
            query: searchQuery,
            categories: selectedCategories,
            page: currentPage,
            page_size: limit,
          });
        } else {
          response = await getAvailableCommunities(currentPage, limit);
        }
      }

      if (response && response.communities) {
        communities = response.communities;
        total = response.total || 0;
        totalPages = response.total_pages || 1;
      } else {
        communities = [];
        total = 0;
        totalPages = 1;
      }
    } catch (err) {
      error = err instanceof Error ? err.message : "Failed to load communities";
      communities = [];
      total = 0;
      totalPages = 1;
    } finally {
      loading = false;
    }
  }
  async function handleJoinCommunity(communityId: string) {
    try {
      await requestToJoinCommunity({ community_id: communityId });

      await loadCommunities();
    } catch (err) {
      error = err instanceof Error ? err.message : "Failed to join community";
    }
  }
  function handleSearch(query: string) {
    searchQuery = query;
    currentPage = 1;
    if (activeTab === "available") {
      loadCommunities();
    }
  }

  function handleCategoryToggle(category: string) {
    if (selectedCategories.includes(category)) {
      selectedCategories = selectedCategories.filter((c) => c !== category);
    } else {
      selectedCategories = [...selectedCategories, category];
    }
    currentPage = 1;
    if (activeTab === "available") {
      loadCommunities();
    }
  }
  function handlePageChange(page: number) {
    currentPage = page;
    loadCommunities();
  }

  function handleLimitChange(newLimit: PaginationOption) {
    limit = newLimit;
    currentPage = 1;
    loadCommunities();
  }

  export function refresh() {
    loadCommunities();
  }
  onMount(() => {
    loadCommunities();
    loadCategories();
  });
</script>

<div class="community-list">
  <!-- Search and Filters (only for available communities) -->
  {#if activeTab === "available"}
    <div class="search-section">
      <SearchBar
        placeholder="Search communities..."
        onsearch={(e) => handleSearch(e.detail.value)}
        bind:value={searchQuery}
      />
      <button
        type="button"
        class="filter-toggle"
        class:active={showFilters}
        onclick={() => (showFilters = !showFilters)}
      >
        <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
          <path
            d="M3 17v2h6v-2H3zM3 5v2h10V5H3zm10 16v-2h8v-2h-8v-2h-2v6h2zM7 9v2H3v2h4v2h2V9H7zm14 4v-2H11v2h10zm-6-4h2V7h4V5h-4V3h-2v6z"
          />
        </svg>
        Filters
      </button>
    </div>

    {#if showFilters}
      <div class="filters-panel">
        <h4>Categories</h4>
        <div class="category-filters">
          {#each categories as category (category.id)}
            <button
              type="button"
              class="category-chip"
              class:selected={selectedCategories.includes(category.name)}
              onclick={() => handleCategoryToggle(category.name)}
            >
              {category.name}
            </button>
          {/each}
        </div>

        {#if selectedCategories.length > 0}
          <button
            type="button"
            class="clear-filters"
            onclick={() => {
              selectedCategories = [];
              loadCommunities();
            }}
          >
            Clear all filters
          </button>
        {/if}
      </div>
    {/if}
  {/if}
  <!-- Results Summary -->
  {#if !loading}
    <div class="results-summary">
      <span class="total-count">
        {#if total > 0}
          Showing {(currentPage - 1) * limit + 1}-{Math.min(
            currentPage * limit,
            total
          )} of {total} communities
          {#if totalPages > 1}(Page {currentPage} of {totalPages}){/if}
        {:else}
          No communities found
        {/if}
      </span>
      {#if activeTab === "available" && (searchQuery || selectedCategories.length > 0)}
        <span class="search-info">
          {#if searchQuery}for "{searchQuery}"{/if}
          {#if selectedCategories.length > 0}
            in {selectedCategories.join(", ")}
          {/if}
        </span>
      {/if}
      <!-- Pagination options for all tabs -->
      {#if total > 0}
        <div class="pagination-options">
          <span class="pagination-label">Show:</span>
          {#each PAGINATION_OPTIONS as option (option)}
            <button
              type="button"
              class="pagination-option"
              class:active={limit === option}
              onclick={() => handleLimitChange(option)}
            >
              {option}
            </button>
          {/each}
          <span class="pagination-label">per page</span>
        </div>
      {/if}
    </div>
  {/if}

  <!-- Communities Grid -->
  {#if loading}
    <LoadingSpinner />
  {:else if error}
    <div class="error-message">
      <p>{error}</p>
      <button type="button" onclick={loadCommunities}>Try Again</button>
    </div>
  {:else if communities.length === 0}
    <div class="empty-state">
      {#if activeTab === "joined"}
        <h3>No joined communities</h3>
        <p>
          You haven't joined any communities yet. Explore available communities
          to get started!
        </p>
      {:else if activeTab === "pending"}
        <h3>No pending requests</h3>
        <p>You don't have any pending join requests.</p>
      {:else}
        <h3>No communities found</h3>
        <p>Try adjusting your search or filters to find communities.</p>
      {/if}
    </div>
  {:else}
    <div class="communities-grid">
      {#each communities as community (community.id)}
        {#if activeTab === "pending"}
          <PendingCommunityCard {community} />
        {:else}<CommunityCard
            {community}
            showJoinButton={activeTab === "available"}
            onjoin={() => handleJoinCommunity(community.id)}
          />
        {/if}
      {/each}
    </div>

    <!-- Pagination -->
    {#if totalPages > 1}
      <Pagination
        {currentPage}
        {totalPages}
        onpagechange={(e) => handlePageChange(e.detail.page)}
      />
    {/if}
  {/if}
</div>

<style>
  .community-list {
    width: 100%;
    max-width: 1200px;
    margin: 0 auto;
    padding: 0 16px;
  }

  .search-section {
    display: flex;
    gap: 12px;
    margin-bottom: 24px;
    align-items: center;
  }

  .filter-toggle {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 12px 16px;
    border: 1px solid rgb(207, 217, 222);
    border-radius: 9999px;
    background: white;
    color: rgb(15, 20, 25);
    font-weight: 500;
    cursor: pointer;
    transition: all 0.2s;
  }

  .filter-toggle:hover {
    background: rgb(247, 249, 249);
  }

  .filter-toggle.active {
    background: rgb(29, 155, 240);
    color: white;
    border-color: rgb(29, 155, 240);
  }

  .filters-panel {
    background: white;
    border: 1px solid rgb(239, 243, 244);
    border-radius: 16px;
    padding: 20px;
    margin-bottom: 24px;
  }

  .filters-panel h4 {
    margin: 0 0 16px 0;
    font-size: 16px;
    font-weight: 700;
    color: rgb(15, 20, 25);
  }

  .category-filters {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-bottom: 16px;
  }

  .category-chip {
    padding: 8px 16px;
    border: 1px solid rgb(207, 217, 222);
    border-radius: 20px;
    background: white;
    color: rgb(15, 20, 25);
    font-size: 14px;
    cursor: pointer;
    transition: all 0.2s;
  }

  .category-chip:hover {
    background: rgb(247, 249, 249);
  }

  .category-chip.selected {
    background: rgb(29, 155, 240);
    color: white;
    border-color: rgb(29, 155, 240);
  }

  .clear-filters {
    color: rgb(29, 155, 240);
    background: none;
    border: none;
    font-size: 14px;
    cursor: pointer;
    text-decoration: underline;
  }
  .results-summary {
    display: flex;
    gap: 8px;
    margin-bottom: 20px;
    font-size: 15px;
    color: rgb(83, 100, 113);
    align-items: center;
    flex-wrap: wrap;
  }

  .total-count {
    font-weight: 700;
    color: rgb(15, 20, 25);
  }

  .pagination-options {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-left: auto;
  }

  .pagination-label {
    font-size: 14px;
    color: rgb(83, 100, 113);
  }

  .pagination-option {
    padding: 6px 12px;
    border: 1px solid rgb(207, 217, 222);
    border-radius: 6px;
    background: white;
    color: rgb(15, 20, 25);
    font-size: 14px;
    font-weight: 500;
    cursor: pointer;
    transition: all 0.2s;
    min-width: 40px;
  }

  .pagination-option:hover {
    background: rgb(247, 249, 249);
    border-color: rgb(29, 155, 240);
  }

  .pagination-option.active {
    background: rgb(29, 155, 240);
    color: white;
    border-color: rgb(29, 155, 240);
  }

  .communities-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
    gap: 20px;
    margin-bottom: 32px;
  }

  .empty-state {
    text-align: center;
    padding: 60px 20px;
    color: rgb(83, 100, 113);
  }

  .empty-state h3 {
    margin: 0 0 12px 0;
    font-size: 31px;
    font-weight: 800;
    color: rgb(15, 20, 25);
  }

  .empty-state p {
    margin: 0;
    font-size: 15px;
    line-height: 1.5;
  }

  .error-message {
    text-align: center;
    padding: 40px 20px;
    color: rgb(244, 33, 46);
  }

  .error-message button {
    margin-top: 16px;
    padding: 8px 16px;
    background: rgb(29, 155, 240);
    color: white;
    border: none;
    border-radius: 20px;
    cursor: pointer;
  }
  @media (max-width: 768px) {
    .search-section {
      flex-direction: column;
      align-items: stretch;
    }

    .communities-grid {
      grid-template-columns: 1fr;
      gap: 16px;
    }

    .category-filters {
      gap: 6px;
    }

    .category-chip {
      padding: 6px 12px;
      font-size: 13px;
    }

    .results-summary {
      flex-direction: column;
      align-items: flex-start;
      gap: 12px;
    }

    .pagination-options {
      margin-left: 0;
      justify-content: flex-start;
    }

    .pagination-option {
      padding: 8px 12px;
      font-size: 13px;
    }
  }
</style>

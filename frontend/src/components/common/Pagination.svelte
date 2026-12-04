<script lang="ts">
  export let currentPage = 1;
  export let totalPages = 1;
  export let showFirstLast = true;
  export let showPrevNext = true;
  export let maxVisiblePages = 5;
  export let onpagechange:
    | ((event: { detail: { page: number } }) => void)
    | undefined = undefined;

  $: visiblePages = generateVisiblePages(
    currentPage,
    totalPages,
    maxVisiblePages
  );

  function generateVisiblePages(
    current: number,
    total: number,
    max: number
  ): number[] {
    if (total <= max) {
      return Array.from({ length: total }, (_, i) => i + 1);
    }

    const half = Math.floor(max / 2);
    let start = Math.max(1, current - half);
    const end = Math.min(total, start + max - 1);

    if (end - start < max - 1) {
      start = Math.max(1, end - max + 1);
    }

    return Array.from({ length: end - start + 1 }, (_, i) => start + i);
  }
  function goToPage(page: number) {
    if (page >= 1 && page <= totalPages && page !== currentPage) {
      onpagechange?.({ detail: { page } });
    }
  }

  function goToPrevious() {
    if (currentPage > 1) {
      goToPage(currentPage - 1);
    }
  }

  function goToNext() {
    if (currentPage < totalPages) {
      goToPage(currentPage + 1);
    }
  }
</script>

{#if totalPages > 1}
  <nav class="pagination" aria-label="Pagination">
    <div class="pagination-wrapper">
      <!-- First page -->
      {#if showFirstLast && currentPage > 1}
        <button
          type="button"
          class="pagination-button"
          on:click={() => goToPage(1)}
          aria-label="Go to first page"
        >
          <svg
            width="16"
            height="16"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
          >
            <polyline points="11,17 6,12 11,7"></polyline>
            <polyline points="18,17 13,12 18,7"></polyline>
          </svg>
        </button>
      {/if}

      <!-- Previous page -->
      {#if showPrevNext}
        <button
          type="button"
          class="pagination-button"
          class:disabled={currentPage === 1}
          on:click={goToPrevious}
          disabled={currentPage === 1}
          aria-label="Go to previous page"
        >
          <svg
            width="16"
            height="16"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
          >
            <polyline points="15,18 9,12 15,6"></polyline>
          </svg>
        </button>
      {/if}
      {#each visiblePages as page (page)}
        <button
          type="button"
          class="pagination-button page-number"
          class:active={page === currentPage}
          on:click={() => goToPage(page)}
          aria-label="Go to page {page}"
          aria-current={page === currentPage ? "page" : undefined}
        >
          {page}
        </button>
      {/each}

      {#if showPrevNext}
        <button
          type="button"
          class="pagination-button"
          class:disabled={currentPage === totalPages}
          on:click={goToNext}
          disabled={currentPage === totalPages}
          aria-label="Go to next page"
        >
          <svg
            width="16"
            height="16"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
          >
            <polyline points="9,18 15,12 9,6"></polyline>
          </svg>
        </button>
      {/if}

      <!-- Last page -->
      {#if showFirstLast && currentPage < totalPages}
        <button
          type="button"
          class="pagination-button"
          on:click={() => goToPage(totalPages)}
          aria-label="Go to last page"
        >
          <svg
            width="16"
            height="16"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
          >
            <polyline points="13,17 18,12 13,7"></polyline>
            <polyline points="6,17 11,12 6,7"></polyline>
          </svg>
        </button>
      {/if}
    </div>

    <div class="pagination-info">
      Page {currentPage} of {totalPages}
    </div>
  </nav>
{/if}

<style>
  .pagination {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 12px;
    margin-top: 24px;
  }

  .pagination-wrapper {
    display: flex;
    align-items: center;
    gap: 4px;
  }
  .pagination-button {
    display: flex;
    align-items: center;
    justify-content: center;
    min-width: 40px;
    height: 40px;
    padding: 8px;
    border: 1px solid var(--border-color);
    background: var(--background-primary);
    color: var(--text-primary);
    border-radius: 6px;
    cursor: pointer;
    transition: all 0.2s ease;
    font-size: 14px;
    font-weight: 500;
  }

  .pagination-button:hover:not(.disabled):not(.active) {
    background: var(--background-hover);
    border-color: var(--border-color);
  }

  .pagination-button.active {
    background: var(--accent-color);
    border-color: var(--accent-color);
    color: #ffffff;
  }

  .pagination-button.disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .pagination-button.page-number {
    font-variant-numeric: tabular-nums;
  }

  .pagination-info {
    font-size: 14px;
    color: var(--text-secondary);
    font-weight: 400;
  }

  /* Responsive */
  @media (max-width: 768px) {
    .pagination-wrapper {
      gap: 2px;
    }

    .pagination-button {
      min-width: 36px;
      height: 36px;
      font-size: 13px;
    }

    .pagination-info {
      font-size: 13px;
    }
  }
</style>

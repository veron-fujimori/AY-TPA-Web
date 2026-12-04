<script lang="ts">
  export let placeholder = "Search...";
  export let value = "";
  export let disabled = false;
  export let onsearch:
    | ((event: { detail: { value: string } }) => void)
    | undefined = undefined;
  export let oninput:
    | ((event: { detail: { value: string } }) => void)
    | undefined = undefined;
  export let onclear: (() => void) | undefined = undefined;

  function handleInput(event: Event) {
    const target = event.target as HTMLInputElement;
    value = target.value;
    oninput?.({ detail: { value } });
  }

  function handleSubmit(event: Event) {
    event.preventDefault();
    onsearch?.({ detail: { value } });
  }

  function clearSearch() {
    value = "";
    onclear?.();
  }
</script>

<form class="search-bar" on:submit={handleSubmit}>
  <div class="search-input-wrapper">
    <div class="search-icon">
      <svg
        width="20"
        height="20"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="2"
      >
        <circle cx="11" cy="11" r="8"></circle>
        <path d="M21 21l-4.35-4.35"></path>
      </svg>
    </div>

    <input
      type="text"
      bind:value
      {placeholder}
      {disabled}
      class="search-input"
      on:input={handleInput}
    />

    {#if value}
      <button
        type="button"
        class="clear-button"
        on:click={clearSearch}
        aria-label="Clear search"
      >
        <svg
          width="16"
          height="16"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
        >
          <line x1="18" y1="6" x2="6" y2="18"></line>
          <line x1="6" y1="6" x2="18" y2="18"></line>
        </svg>
      </button>
    {/if}
  </div>
</form>

<style>
  .search-bar {
    width: 100%;
  }
  .search-input-wrapper {
    position: relative;
    display: flex;
    align-items: center;
    background: var(--background-secondary);
    border: 1px solid var(--border-color);
    border-radius: 9999px;
    padding: 12px 16px;
    transition: all 0.2s ease;
  }

  .search-input-wrapper:focus-within {
    background: var(--background-primary);
    border-color: var(--accent-color);
    box-shadow: 0 0 0 2px var(--accent-color-muted);
  }

  .search-icon {
    color: var(--text-secondary);
    margin-right: 12px;
    flex-shrink: 0;
  }

  .search-input {
    flex: 1;
    border: none;
    background: transparent;
    outline: none;
    font-size: 15px;
    color: var(--text-primary);
    font-family: inherit;
  }

  .search-input::placeholder {
    color: var(--text-secondary);
  }

  .clear-button {
    background: none;
    border: none;
    cursor: pointer;
    padding: 4px;
    border-radius: 50%;
    color: var(--text-secondary);
    transition: all 0.2s ease;
    margin-left: 8px;
    flex-shrink: 0;
  }

  .clear-button:hover {
    background: var(--background-hover);
    color: var(--text-primary);
  }
</style>

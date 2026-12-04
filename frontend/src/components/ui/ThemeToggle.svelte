<script lang="ts">
  import { theme } from "@/stores/themeStore";

  function toggleTheme() {
    theme.toggle();
  }
</script>

<button
  on:click={toggleTheme}
  class="theme-toggle"
  aria-label="Toggle theme"
  type="button"
>
  <div class="toggle-icon">
    {#if $theme === "dark"}
      <!-- Sun icon for light mode -->
      <svg
        width="20"
        height="20"
        viewBox="0 0 24 24"
        fill="none"
        xmlns="http://www.w3.org/2000/svg"
      >
        <circle cx="12" cy="12" r="5" stroke="currentColor" stroke-width="2" />
        <path
          d="M12 1v2m0 18v2M4.22 4.22l1.42 1.42m12.72 12.72l1.42 1.42M1 12h2m18 0h2M4.22 19.78l1.42-1.42M18.36 5.64l1.42-1.42"
          stroke="currentColor"
          stroke-width="2"
        />
      </svg>
    {:else}
      <!-- Moon icon for dark mode -->
      <svg
        width="20"
        height="20"
        viewBox="0 0 24 24"
        fill="none"
        xmlns="http://www.w3.org/2000/svg"
      >
        <path
          d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"
          stroke="currentColor"
          stroke-width="2"
          fill="currentColor"
        />
      </svg>
    {/if}
  </div>
  <span class="toggle-text">
    {$theme === "dark" ? "Light" : "Dark"} Mode
  </span>
</button>

<style lang="scss">
  .theme-toggle {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.5rem 1rem;
    background: transparent;
    border: 1px solid var(--border-color);
    border-radius: 0.5rem;
    color: var(--text-primary);
    cursor: pointer;
    transition: all 0.2s ease;
    font-size: 0.875rem;
    font-weight: 500;

    &:hover {
      background: var(--bg-secondary);
      border-color: var(--accent-primary);
    }

    &:focus {
      outline: none;
      border-color: var(--accent-primary);
      box-shadow: 0 0 0 2px rgba(29, 155, 240, 0.2);
    }

    .toggle-icon {
      display: flex;
      align-items: center;
      justify-content: center;
      width: 20px;
      height: 20px;
    }

    .toggle-text {
      white-space: nowrap;
    }
  }

  /* Responsive design */
  @media (max-width: 768px) {
    .theme-toggle {
      padding: 0.375rem 0.75rem;
      font-size: 0.8rem;

      .toggle-icon {
        width: 18px;
        height: 18px;
      }
    }
  }

  /* Icon-only version for very small screens */
  @media (max-width: 480px) {
    .theme-toggle {
      padding: 0.5rem;
      min-width: 40px;

      .toggle-text {
        display: none;
      }
    }
  }
</style>

<script lang="ts">
  export let size: "small" | "medium" | "large" = "medium";
  export let color: "primary" | "secondary" = "primary";

  const sizeClasses = {
    small: "w-4 h-4",
    medium: "w-6 h-6",
    large: "w-8 h-8",
  };

  const colorClasses = {
    primary: "text-accent-blue",
    secondary: "text-text-secondary",
  };
</script>

<div
  class="loading-spinner {sizeClasses[size]} {colorClasses[color]}"
  role="status"
  aria-label="Loading"
>
  <svg class="animate-spin" fill="none" viewBox="0 0 24 24">
    <circle
      class="opacity-25"
      cx="12"
      cy="12"
      r="10"
      stroke="currentColor"
      stroke-width="4"
    ></circle>
    <path
      class="opacity-75"
      fill="currentColor"
      d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
    ></path>
  </svg>
</div>

<style>
  .loading-spinner {
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }

  .animate-spin {
    animation: spin 1s linear infinite;
  }

  @keyframes spin {
    from {
      transform: rotate(0deg);
    }
    to {
      transform: rotate(360deg);
    }
  }

  .w-4 {
    width: 1rem;
  }
  .h-4 {
    height: 1rem;
  }
  .w-6 {
    width: 1.5rem;
  }
  .h-6 {
    height: 1.5rem;
  }
  .w-8 {
    width: 2rem;
  }
  .h-8 {
    height: 2rem;
  }
  .text-accent-blue {
    color: var(--accent-color);
  }

  .text-text-secondary {
    color: var(--text-secondary);
  }
</style>

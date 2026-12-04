<script lang="ts">
  import { theme, type Theme } from "@/stores/themeStore";
  import { onMount } from "svelte";

  let mounted = false;

  function toggleTheme() {
    theme.update((currentTheme: Theme) =>
      currentTheme === "light" ? "dark" : "light"
    );
  }

  onMount(() => {
    mounted = true;
  });
</script>

<button
  type="button"
  on:click={toggleTheme}
  class="theme-toggle-btn"
  class:mounted
  class:light={$theme === "light"}
  class:dark={$theme === "dark"}
  aria-label="Ganti Tema"
  title="Ganti Tema"
>
  <div class="icon-container">
    <svg
      class="icon sun"
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      stroke-width="2"
      stroke-linecap="round"
      stroke-linejoin="round"
      ><circle cx="12" cy="12" r="5"></circle><line
        x1="12"
        y1="1"
        x2="12"
        y2="3"
      ></line><line x1="12" y1="21" x2="12" y2="23"></line><line
        x1="4.22"
        y1="4.22"
        x2="5.64"
        y2="5.64"
      ></line><line x1="18.36" y1="18.36" x2="19.78" y2="19.78"></line><line
        x1="1"
        y1="12"
        x2="3"
        y2="12"
      ></line><line x1="21" y1="12" x2="23" y2="12"></line><line
        x1="4.22"
        y1="19.78"
        x2="5.64"
        y2="18.36"
      ></line><line x1="18.36" y1="5.64" x2="19.78" y2="4.22"></line></svg
    >
    <svg
      class="icon moon"
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      stroke-width="2"
      stroke-linecap="round"
      stroke-linejoin="round"
      ><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"></path></svg
    >
  </div>
</button>

<style lang="scss">
  .theme-toggle-btn {
    background-color: var(--bg-secondary);
    color: var(--text-secondary);
    border: 1px solid var(--border-primary);
    border-radius: var(--border-radius-round);
    width: 48px;
    height: 48px;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 0;
    position: fixed;
    bottom: 2rem;
    right: 2rem;
    z-index: 1000;
    box-shadow: var(--shadow-md);
    cursor: pointer;
    overflow: hidden;
    transform: translateY(100px);
    opacity: 0;
    transition: all 0.5s cubic-bezier(0.175, 0.885, 0.32, 1.275);

    &.mounted {
      transform: translateY(0);
      opacity: 1;
    }

    &:hover {
      background-color: var(--button-secondary-hover-bg);
      color: var(--text-primary);
      transform: translateY(-3px);
      box-shadow: var(--shadow-lg);
    }

    &:active {
      transform: translateY(-1px);
      box-shadow: var(--shadow-md);
    }

    .icon-container {
      position: relative;
      width: 24px;
      height: 24px;
    }

    .icon {
      width: 24px;
      height: 24px;
      position: absolute;
      top: 0;
      left: 0;
      transition:
        transform 0.5s cubic-bezier(0.68, -0.55, 0.27, 1.55),
        opacity 0.5s cubic-bezier(0.68, -0.55, 0.27, 1.55);
    }

    .sun {
      opacity: 0;
      transform: rotate(90deg) scale(0.5);
    }

    .moon {
      opacity: 0;
      transform: rotate(-90deg) scale(0.5);
    }

    &.light {
      .sun {
        opacity: 0;
        transform: rotate(90deg) scale(0.5);
      }

      .moon {
        opacity: 1;
        transform: rotate(0) scale(1);
      }
    }

    &.dark {
      .sun {
        opacity: 1;
        transform: rotate(0) scale(1);
      }

      .moon {
        opacity: 0;
        transform: rotate(-90deg) scale(0.5);
      }
    }
  }
</style>

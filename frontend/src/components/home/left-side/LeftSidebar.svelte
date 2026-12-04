<script lang="ts">
  import { link } from "svelte-routing";
  import { authStore } from "../../../stores/authStore";
  import { isCreateThreadModalOpen } from "../../../stores/uiStore";
  import { logoutUser } from "@/lib/utils/auth";
  import { theme } from "@/stores/themeStore";

  let showLogoutPopup = false;
  // Get current path for active tab highlighting
  $: currentPath =
    typeof window !== "undefined" ? window.location.pathname : "";

  // Function to check if a path is active
  function isActive(path: string): boolean {
    if (path === "/home") {
      return currentPath === "/" || currentPath === "/home";
    }
    if (path.includes("/profile/") && currentPath.includes("/profile/")) {
      return true;
    }
    return currentPath === path || currentPath.startsWith(path + "/");
  }

  function openCreateThreadModal() {
    isCreateThreadModalOpen.set(true);
  }

  function toggleLogoutPopup() {
    showLogoutPopup = !showLogoutPopup;
  }
  function toggleTheme() {
    theme.update((current) => (current === "light" ? "dark" : "light"));
  }
  const moonIcon =
    '<svg viewBox="0 0 24 24" fill="currentColor"><path d="M20.742 13.045a8.088 8.088 0 0 1-2.077.271c-2.135 0-4.14-.83-5.646-2.336a8.025 8.025 0 0 1-2.064-7.723A1 1 0 0 0 9.73 2.034a10.014 10.014 0 0 0-4.489 2.582c-3.898 3.898-3.898 10.243 0 14.143a9.937 9.937 0 0 0 7.072 2.93 9.93 9.93 0 0 0 7.07-2.929 10.007 10.007 0 0 0 2.583-4.491 1.001 1.001 0 0 0-1.224-1.224zm-2.772 4.301a7.947 7.947 0 0 1-5.656 2.343 7.953 7.953 0 0 1-5.658-2.344c-3.118-3.119-3.118-8.195 0-11.314a7.923 7.923 0 0 1 2.06-1.483 10.027 10.027 0 0 0 2.89 7.848 9.972 9.972 0 0 0 7.848 2.891 8.036 8.036 0 0 1-1.484 2.059z"/></svg>';
  const sunIcon =
    '<svg viewBox="0 0 24 24" fill="currentColor"><path d="M12 2.5a1 1 0 0 1 1 1v2a1 1 0 1 1-2 0v-2a1 1 0 0 1 1-1zM21 12a1 1 0 0 1-1 1h-2a1 1 0 1 1 0-2h2a1 1 0 0 1 1 1zM6 12a1 1 0 0 1-1 1H3a1 1 0 1 1 0-2h2a1 1 0 0 1 1 1zM6.447 7.553a1 1 0 0 1 0-1.414l1.414-1.414a1 1 0 0 1 1.414 1.414L7.861 7.553a1 1 0 0 1-1.414 0zM19.071 16.971a1 1 0 0 1-1.414 0l-1.414-1.414a1 1 0 1 1 1.414-1.414l1.414 1.414a1 1 0 0 1 0 1.414zM16.971 6.139a1 1 0 0 1 1.414-1.414l1.414 1.414a1 1 0 1 1-1.414 1.414L16.971 6.139zM7.861 16.97a1 1 0 1 1-1.414 1.415l-1.414-1.414a1 1 0 0 1 1.414-1.414l1.414 1.414zM12 6.5a5.5 5.5 0 1 1 0 11 5.5 5.5 0 0 1 0-11zm0 2a3.5 3.5 0 1 0 0 7 3.5 3.5 0 0 0 0-7zM12 16.5a1 1 0 0 1 1 1v2a1 1 0 1 1-2 0v-2a1 1 0 0 1 1-1z"/></svg>';
  const icons = {
    home: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m3 9 9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/><polyline points="9,22 9,12 15,12 15,22"/></svg>',
    explore:
      '<svg viewBox="0 0 24 24" fill="currentColor"><path d="M10.25 3.75c-3.59 0-6.5 2.91-6.5 6.5s2.91 6.5 6.5 6.5c1.795 0 3.419-.726 4.596-1.904 1.178-1.177 1.904-2.801 1.904-4.596 0-3.59-2.91-6.5-6.5-6.5zm-8.5 6.5c0-4.694 3.806-8.5 8.5-8.5s8.5 3.806 8.5 8.5c0 1.986-.682 3.815-1.824 5.262l4.781 4.781-1.414 1.414-4.781-4.781C14.065 17.318 12.236 18 10.25 18c-4.694 0-8.5-3.806-8.5-8.5z"/></svg>',
    notifications:
      '<svg viewBox="0 0 24 24" fill="currentColor"><path d="M19.993 9.042C19.48 5.017 16.054 2 11.996 2s-7.49 3.021-7.999 7.051L2.866 18H7.1c.463 2.282 2.481 4 4.9 4s4.437-1.718 4.9-4h4.234l-1.141-8.958zM12 20c-1.306 0-2.417-.835-2.829-2h5.658c-.412 1.165-1.523 2-2.829 2zm-6.866-4l.847-6.698C6.364 6.272 8.941 4 11.996 4s5.627 2.268 6.013 5.295L18.864 16H5.134z"/></svg>',
    messages:
      '<svg viewBox="0 0 24 24" fill="currentColor"><path d="M1.998 5.5c0-1.381 1.119-2.5 2.5-2.5h15c1.381 0 2.5 1.119 2.5 2.5v13c0 1.381-1.119 2.5-2.5 2.5h-15c-1.381 0-2.5-1.119-2.5-2.5v-13zm2.5-.5c-.276 0-.5.224-.5.5v2.764l8 3.638 8-3.636V5.5c0-.276-.224-.5-.5-.5h-15zm15.5 5.463l-8 3.636-8-3.638V18.5c0 .276.224.5.5.5h15c.276 0 .5-.224.5-.5v-8.037z"/></svg>',
    bookmarks:
      '<svg viewBox="0 0 24 24" fill="currentColor"><path d="M4 4.5C4 3.12 5.119 2 6.5 2h11C18.881 2 20 3.12 20 4.5v18.44l-8-5.71-8 5.71V4.5zM6.5 4c-.276 0-.5.22-.5.5v14.56l6-4.29 6 4.29V4.5c0-.28-.224-.5-.5-.5h-11z"/></svg>',
    communities:
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/></svg>',
    premium:
      '<svg viewBox="0 0 24 24" fill="currentColor"><path d="M18.244 2.25h3.308l-7.227 8.26 8.502 11.24H16.17l-5.214-6.817L4.99 21.75H1.68l7.73-8.835L1.254 2.25H8.08l4.713 6.231zm-1.161 17.52h1.833L7.084 4.126H5.117z"/></svg>',
    profile:
      '<svg viewBox="0 0 24 24" fill="currentColor"><path d="M5.651 19h12.698c-.337-1.8-1.023-3.21-1.945-4.19C15.318 13.65 13.838 13 12 13s-3.317.65-4.404 1.81c-.922.98-1.608 2.39-1.945 4.19zm.486-5.56C7.627 11.85 9.648 11 12 11s4.373.85 5.863 2.44c1.477 1.58 2.366 3.8 2.632 6.46l.11 1.1H3.395l.11-1.1c.266-2.66 1.155-4.88 2.632-6.46zM12 4c-1.105 0-2 .9-2 2s.895 2 2 2 2-.9 2-2-.895-2-2-2zM8 6c0-2.21 1.791-4 4-4s4 1.79 4 4-1.791 4-4 4-4-1.79-4-4z"/></svg>',
    settings:
      '<svg viewBox="0 0 24 24" fill="currentColor"><path d="M10.54 1.75h2.92l1.57 2.36c.11.17.32.25.53.21l2.53-.59 2.17 2.17-.58 2.54c-.05.2.04.41.21.53l2.36 1.57v2.92l-2.36 1.57c-.17.12-.26.33-.21.53l.58 2.54-2.17 2.17-2.53-.59c-.21-.04-.42.04-.53.21l-1.57 2.36h-2.92l-1.58-2.36c-.11-.17-.32-.25-.52-.21l-2.54.59-2.17-2.17.58-2.54c.05-.2-.03-.41-.21-.53l-2.35-1.57v-2.92L4.1 8.97c.18-.12.26-.33.21-.53L3.73 5.9 5.9 3.73l2.54.59c.2.04.41-.04.52-.21l1.58-2.36zm1.07 2l-.98 1.47C10.05 6.08 9 6.5 7.99 6.27l-1.46-.34-.6.6.33 1.46c.24 1.01-.18 2.07-1.05 2.64l-1.47.98v.78l1.47.98c.87.57 1.29 1.63 1.05 2.64l-.33 1.46.6.6 1.46-.34c1.01-.23 2.06.19 2.64 1.05l.98 1.47h.78l.97-1.47c.58-.86 1.63-1.28 2.65-1.05l1.45.34.61-.6-.34-1.46c-.23-1.01.18-2.07 1.05-2.64l1.47-.98v-.78l-1.47-.98c-.87-.57-1.28-1.63-1.05-2.64l.34-1.46-.61-.6-1.45.34c-1.02.23-2.07-.19-2.65-1.05l-.97-1.47h-.78zM12 10.5c-.83 0-1.5.67-1.5 1.5s.67 1.5 1.5 1.5 1.5-.67 1.5-1.5-.67-1.5-1.5-1.5zM8.5 12c0-1.93 1.57-3.5 3.5-3.5s3.5 1.57 3.5 3.5-1.57 3.5-3.5 3.5-3.5-1.57-3.5-3.5z"/></svg>',
    verified:
      '<svg viewBox="0 0 24 24" fill="currentColor"><path d="M22.25 12c0-1.43-.88-2.67-2.19-3.34.46-1.39.2-2.9-.81-3.91s-2.52-1.27-3.91-.81c-.66-1.31-1.91-2.19-3.34-2.19s-2.67.88-3.33 2.19c-1.4-.46-2.91-.2-3.92.81s-1.26 2.52-.8 3.91c-1.31.67-2.2 1.91-2.2 3.34s.89 2.67 2.2 3.34c-.46 1.39-.21 2.9.8 3.91s2.52 1.26 3.91.81c.67 1.31 1.91 2.19 3.34 2.19s2.68-.88 3.34-2.19c1.39.45 2.9.2 3.91-.81s1.27-2.52.81-3.91c1.31-.67 2.19-1.91 2.19-3.34zm-11.71 4.2L6.8 12.46l1.41-1.42 2.26 2.26 4.8-5.23 1.47 1.36-6.2 6.77z"/></svg>',
    grok: '<svg viewBox="0 0 24 24" fill="currentColor"><path d="M12 1.5c-5.79 0-10.5 4.71-10.5 10.5s4.71 10.5 10.5 10.5 10.5-4.71 10.5-10.5S17.79 1.5 12 1.5zM12 20c-4.41 0-8-3.59-8-8s3.59-8 8-8 8 3.59 8 8-3.59 8-8 8zm-1-13h2v6h-2zm0 8h2v2h-2z"/></svg>',
  };
</script>

<div class="left-sidebar">
  <div class="sidebar-content">
    <div class="logo">
      <a href="/home" use:link>AY</a>
    </div>
    <nav class="navigation">
      <ul>
        <li>
          <a href="/home" use:link class:active={isActive("/home")}
            ><span class="icon">{@html icons.home}</span> Home</a
          >
        </li>
        <li>
          <a href="/explore" use:link class:active={isActive("/explore")}
            ><span class="icon">{@html icons.explore}</span> Explore</a
          >
        </li>
        <li>
          <a
            href="/notifications"
            use:link
            class:active={isActive("/notifications")}
            ><span class="icon">{@html icons.notifications}</span> Notifications</a
          >
        </li>
        <li>
          <a href="/chat" use:link class:active={isActive("/chat")}
            ><span class="icon">{@html icons.messages}</span> Messages</a
          >
        </li>
        <li>
          <a href="/bookmarks" use:link class:active={isActive("/bookmarks")}
            ><span class="icon">{@html icons.bookmarks}</span> Bookmarks</a
          >
        </li>
        <li>
          <a href="/community" use:link class:active={isActive("/community")}
            ><span class="icon">{@html icons.communities}</span> Communities</a
          >
        </li>
        <li>
          <a href="/premium" use:link class:active={isActive("/premium")}
            ><span class="icon">{@html icons.premium}</span> Premium</a
          >
        </li>
        <li>
          <a
            href="/profile/{$authStore.user?.username}"
            use:link
            class:active={isActive(`/profile/${$authStore.user?.username}`)}
            ><span class="icon">{@html icons.profile}</span> Profile</a
          >
        </li>
        <li>
          <a href="/settings" use:link class:active={isActive("/settings")}
            ><span class="icon">{@html icons.settings}</span> Settings</a
          >
        </li>
      </ul>
    </nav>

    <button type="button" class="post-button" on:click={openCreateThreadModal}>
      Post
    </button>
    <div class="theme-toggle-container">
      <button
        type="button"
        class="theme-button"
        on:click={toggleTheme}
        aria-label="Toggle theme"
      >
        {#if $theme === "light"}
          <span class="icon">{@html moonIcon}</span> Dark Mode
        {:else}
          <span class="icon">{@html sunIcon}</span> Light Mode
        {/if}
      </button>
    </div>
  </div>

  <div class="user-info-wrapper">
    <button
      type="button"
      class="user-info-button"
      on:click={toggleLogoutPopup}
      on:keydown={toggleLogoutPopup}
      aria-haspopup="true"
      aria-expanded={showLogoutPopup}
    >
      {#if $authStore.user}
        <img
          src={$authStore.user.profilePicture || "/default-avatar.png"}
          alt={$authStore.user?.name || "User profile"}
          class="user-avatar"
          referrerpolicy="no-referrer"
        />
        <div class="user-details">
          <span class="user-name">{$authStore.user.name || "User Name"}</span>
          <span class="user-username"
            >@{$authStore.user.username || "username"}</span
          >
        </div>
        <span class="user-options-icon">...</span>
      {/if}
    </button>

    {#if showLogoutPopup}
      <div class="logout-popup">
        <button type="button" on:click|stopPropagation={logoutUser}
          >Log out @{$authStore.user?.username}</button
        >
        <!-- Add other options like "Add existing account" if needed -->
      </div>
    {/if}
  </div>
</div>

<style>
  @import "@/styles/breakpoints.scss";

  .left-sidebar {
    display: flex;
    flex-direction: column;
    height: 100%;
    padding: 10px 15px;
    color: var(--text-primary);
    background-color: var(--background-primary);
    position: relative;
  }

  .sidebar-content {
    flex-grow: 1;
    display: flex;
    flex-direction: column;
  }

  .logo {
    font-size: 1.8em;
    font-weight: bold;
    margin-bottom: 20px;
    padding: 10px 0;
  }

  .logo a {
    text-decoration: none;
    color: inherit;
  }

  .navigation ul {
    list-style: none;
    padding: 0;
    margin: 0;
  }

  .navigation li {
    margin-bottom: 5px;
  }

  .navigation a,
  .nav-button {
    display: flex;
    align-items: center;
    padding: 12px 10px;
    border-radius: 999px;
    text-decoration: none;
    color: var(--text-primary);
    font-size: 1.1em;
    font-weight: 500;
    transition: background-color 0.2s ease;
    background: none;
    border: none;
    width: auto;
    cursor: pointer;
    text-align: left;
  }

  .navigation a:hover,
  .nav-button:hover {
    background-color: var(--background-hover, rgba(255, 255, 255, 0.1));
  }

  /* Active tab styling */
  .navigation a.active {
    background-color: var(--accent-color, #1d9bf0);
    color: white;
    font-weight: 700;
  }

  .navigation a.active:hover {
    background-color: var(--accent-color-hover, #1a8cd8);
  }

  .navigation .icon {
    margin-right: 15px;
    width: 24px;
    height: 24px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }

  .navigation .icon svg {
    width: 100%;
    height: 100%;
    color: inherit;
  }

  .post-button {
    background-color: var(--accent-color, #1d9bf0);
    color: white;
    border: none;
    border-radius: 999px;
    padding: 15px;
    font-size: 1.1em;
    font-weight: bold;
    cursor: pointer;
    text-align: center;
    margin-top: 20px;
    width: 90%;
    align-self: center;
    transition: background-color 0.2s ease;
  }

  .post-button:hover {
    background-color: var(--accent-color-hover, #1a8cd8);
  }

  .theme-toggle-container {
    margin-top: auto;
    padding-bottom: 10px;
  }

  .theme-button {
    background-color: var(--bg-secondary);
    border: 1px solid var(--border-primary);
    padding: 12px 15px;
    border-radius: 999px;
    width: 100%;
    display: flex;
    align-items: center;
    justify-content: flex-start;
    cursor: pointer;
    transition: all 0.3s var(--animation-curve);
    text-align: left;
    color: var(--text-primary);
    font-family: inherit;
    font-size: 1em;
    font-weight: 600;
    margin-top: 15px;
    box-shadow: var(--shadow-sm);
  }

  .theme-button:hover,
  .theme-button:focus {
    background-color: var(--bg-hover);
    transform: translateY(-2px);
    box-shadow: var(--shadow-md);
    outline: none;
  }

  .theme-button:active {
    transform: translateY(0);
  }

  .theme-button .icon {
    margin-right: 12px;
    width: 24px;
    height: 24px;
    display: inline-flex;
    justify-content: center;
    align-items: center;
    transition: transform 0.3s ease;
    flex-shrink: 0;
  }

  .theme-button .icon svg {
    width: 100%;
    height: 100%;
    color: inherit;
  }

  .theme-button:hover .icon {
    transform: rotate(15deg);
  }

  .user-info-container {
    margin-top: 15px;
    display: flex;
    align-items: center;
    padding: 10px;
    border-radius: 999px;
    cursor: pointer;
    transition: background-color 0.2s ease;
    position: relative;
  }

  .user-info-container:hover {
    background-color: var(--background-hover, rgba(255, 255, 255, 0.1));
  }

  .user-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    margin-right: 10px;
    object-fit: cover;
  }

  .user-details {
    display: flex;
    flex-direction: column;
    flex-grow: 1;
    overflow: hidden;
  }

  .user-name {
    font-weight: bold;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .user-username {
    color: var(--text-secondary);
    font-size: 0.9em;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .user-options-icon {
    margin-left: auto;
    padding-left: 10px;
  }

  .logout-popup {
    position: absolute;
    bottom: 100%;
    left: 0;
    width: calc(100% - 20px);
    margin-bottom: 10px;
    background-color: var(--background-elevated, #fff);
    border: 1px solid var(--border-color);
    border-radius: 8px;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
    padding: 5px;
    z-index: 100;
    color: var(--text-primary);
  }

  .logout-popup button {
    display: block;
    width: 100%;
    padding: 10px 15px;
    background: none;
    border: none;
    color: inherit;
    text-align: left;
    cursor: pointer;
    font-weight: bold;
    border-radius: 4px;
  }

  .logout-popup button:hover {
    background-color: var(--background-hover);
  }

  .user-info-wrapper {
    margin-top: 15px;
    position: relative;
  }

  .user-info-button {
    background: none;
    border: none;
    padding: 10px;
    border-radius: 999px;
    width: 100%;
    display: flex;
    align-items: center;
    cursor: pointer;
    transition: background-color 0.2s ease;
    text-align: left;
    color: inherit;
    font-family: inherit;
    font-size: inherit;
  }

  .user-info-button:hover,
  .user-info-button:focus {
    background-color: var(--background-hover, rgba(255, 255, 255, 0.1));
    outline: none;
  }

  /* Tablet: Condensed sidebar (only icons) */
  @include tablet {
    .left-sidebar {
      padding: 10px 5px;
      width: 70px;
      max-width: 70px;
    }

    .logo {
      text-align: center;
      font-size: 1.5em;
      margin-bottom: 15px;
    }

    .navigation a,
    .nav-button {
      padding: 12px;
      justify-content: center;
      font-size: 0;
    }

    .navigation .icon {
      margin-right: 0;
      width: 28px;
      height: 28px;
    }

    /* Hide text labels on tablet */
    .navigation a span:not(.icon),
    .theme-button span:not(.icon) {
      display: none;
    }

    .post-button {
      width: 50px;
      height: 50px;
      border-radius: 50%;
      font-size: 24px;
      padding: 0;
      display: flex;
      align-items: center;
      justify-content: center;
      color: transparent;
    }

    .post-button::before {
      content: "+";
      font-size: 28px;
      font-weight: bold;
      color: white;
    }

    .theme-button {
      padding: 12px;
      justify-content: center;
    }

    .theme-button .icon {
      margin-right: 0;
    }

    .user-info-button {
      justify-content: center;
      padding: 10px 5px;
    }

    .user-details,
    .user-options-icon {
      display: none;
    }

    .user-avatar {
      margin-right: 0;
      width: 32px;
      height: 32px;
    }

    .logout-popup {
      left: 70px;
      width: 200px;
      margin-left: 10px;
    }
  }

  /* Mobile: Completely hidden (handled by HomePage grid) */
  @include mobile {
    .left-sidebar {
      display: none;
    }
  }
</style>

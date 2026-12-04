<script lang="ts">
  import { Router, Route } from "svelte-routing";
  import { onMount } from "svelte";
  import { initializeAuth } from "./lib/utils/auth";
  import { authStore } from "./stores/authStore";
  import routes from "./routes/routes";
  import RedirectHelper from "@/components/shared/RedirectHelper.svelte";
  import Notification from "@/components/shared/Notification.svelte";
  export let url = "";

  $: ({ isLoading, isAuthenticated, user } = $authStore);

  let currentPath = "";
  if (typeof window !== "undefined") {
    currentPath = window.location.pathname;
  }

  onMount(() => {
    initializeAuth();
  });
</script>

<Notification />

{#if isLoading}
  <div class="global-loading-indicator">Santai Dulu Kawan...</div>
{:else}
  <Router {url}>
    {#key currentPath}
      {#each routes as route (route.path)}
        <Route path={route.path} let:params>
          {@const isAdmin = user?.isAdmin || false}
          {@const requiresAuth = !!route.requiresAuth}
          {@const requiresAdmin = !!route.requiresAdmin}
          {@const guestOnly = !!route.guestOnly}

          {#if requiresAuth && !isAuthenticated}
            <RedirectHelper to="/login" message="Redirecting to Login Page" />
          {:else if requiresAdmin && (!isAuthenticated || !isAdmin)}
            <RedirectHelper to="/admin/login" message="Admin access required" />
          {:else if guestOnly && isAuthenticated}
            <RedirectHelper to="/home" message="Redirecting to Home Page" />
          {:else}
            <svelte:component this={route.component} {params} />
          {/if}
        </Route>
      {/each}
    {/key}
  </Router>
{/if}

<style>
  :global(main) {
    padding: 0;
    margin: 0;
  }
  .global-loading-indicator {
    padding: 30px;
    font-size: 1.2em;
    color: #555;
    font-style: italic;
    text-align: center;
    position: relative;
    display: inline-block;
  }
  .global-loading-indicator::after {
    content: "⏳";
    position: absolute;
    top: 0;
    left: 50%;
    transform: translateX(-50%);
    animation: rotate 1.5s linear infinite;
  }
  @keyframes rotate {
    0% {
      transform: translateX(-50%) rotate(0deg);
    }
    100% {
      transform: translateX(-50%) rotate(360deg);
    }
  }
</style>

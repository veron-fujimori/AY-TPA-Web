<script lang="ts">
  import { onMount } from "svelte";
  import { navigate } from "svelte-routing";
  import { authStore } from "../../stores/authStore";
  import UserManagement from "../../components/admin/UserManagement.svelte";
  import CommunityManagement from "../../components/admin/CommunityManagement.svelte";
  import ReportManagement from "../../components/admin/ReportManagement.svelte";
  import PremiumRequestManagement from "../../components/admin/PremiumRequestManagement.svelte";
  import CategoryManagement from "../../components/admin/CategoryManagement.svelte";
  import NewsletterManagement from "../../components/admin/NewsletterManagement.svelte";
  let activeTab = "users";

  $: ({ user } = $authStore);

  onMount(() => {
    // Check admin access
    if (!$authStore.isAuthenticated || !$authStore.user?.isAdmin) {
      navigate("/admin/login");
      return;
    }
  });
  function logout() {
    authStore.setUnauthenticated("Logged out");
    localStorage.removeItem("accessToken");
    localStorage.removeItem("refreshToken");
    navigate("/admin/login");
  }
  const tabs = [
    {
      id: "users",
      label: "Users",
      icon: `<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"></path>
        <circle cx="9" cy="7" r="4"></circle>
        <path d="m22 21-2-2"></path>
        <path d="m20 19-2-2"></path>
      </svg>`,
    },
    {
      id: "communities",
      label: "Communities",
      icon: `<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <path d="M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"></path>
        <polyline points="9,22 9,12 15,12 15,22"></polyline>
      </svg>`,
    },
    {
      id: "reports",
      label: "Reports",
      icon: `<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3Z"></path>
        <path d="M12 9v4"></path>
        <path d="m12 17 .01 0"></path>
      </svg>`,
    },
    {
      id: "premium",
      label: "Premium Requests",
      icon: `<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <polygon points="12,2 15.09,8.26 22,9 17,14.14 18.18,21.02 12,17.77 5.82,21.02 7,14.14 2,9 8.91,8.26"></polygon>
      </svg>`,
    },
    {
      id: "categories",
      label: "Categories",
      icon: `<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"></path>
      </svg>`,
    },
    {
      id: "newsletter",
      label: "Newsletter",
      icon: `<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <path d="M4 4h16c1.1 0 2 .9 2 2v12c0 1.1-.9 2-2 2H4c-1.1 0-2-.9-2-2V6c0-1.1.9-2 2-2z"></path>
        <polyline points="22,6 12,13 2,6"></polyline>
      </svg>`,
    },
  ];
</script>

<svelte:head>
  <title>Admin Dashboard - TPA</title>
</svelte:head>

<div class="admin-dashboard">
  <!-- Header -->
  <header class="admin-header">
    <div class="header-content">
      <h1>Admin Dashboard</h1>
      <div class="header-actions">
        <span class="admin-user">Welcome, {user?.name || "Admin"}</span>
        <button type="button" class="logout-btn" on:click={logout}>
          <svg
            width="16"
            height="16"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"></path>
            <polyline points="16,17 21,12 16,7"></polyline>
            <line x1="21" y1="12" x2="9" y2="12"></line>
          </svg>
          Logout
        </button>
      </div>
    </div>
  </header>
  <!-- Navigation Tabs -->
  <nav class="admin-nav">
    <div class="nav-tabs">
      {#each tabs as tab (tab.id)}
        <button
          type="button"
          class="nav-tab"
          class:active={activeTab === tab.id}
          on:click={() => (activeTab = tab.id)}
        >
          <span class="tab-label">{tab.label}</span>
        </button>
      {/each}
    </div>
  </nav>

  <!-- Content Area -->
  <main class="admin-content">
    {#if activeTab === "users"}
      <UserManagement />
    {:else if activeTab === "communities"}
      <CommunityManagement />
    {:else if activeTab === "reports"}
      <ReportManagement />
    {:else if activeTab === "premium"}
      <PremiumRequestManagement />
    {:else if activeTab === "categories"}
      <CategoryManagement />
    {:else if activeTab === "newsletter"}
      <NewsletterManagement />
    {/if}
  </main>
</div>

<style>
  .admin-dashboard {
    min-height: 100vh;
    background: #f8fafc;
  }

  .admin-header {
    background: white;
    border-bottom: 1px solid #e2e8f0;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  }

  .header-content {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1rem 2rem;
    max-width: 1400px;
    margin: 0 auto;
  }

  .header-content h1 {
    margin: 0;
    color: #1e293b;
    font-size: 1.5rem;
    font-weight: 700;
  }

  .header-actions {
    display: flex;
    align-items: center;
    gap: 1rem;
  }

  .admin-user {
    color: #64748b;
    font-size: 0.9rem;
  }
  .logout-btn {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 8px 12px;
    background: #ef4444;
    color: white;
    border: none;
    border-radius: 6px;
    font-size: 0.9rem;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .logout-btn:hover {
    background: #dc2626;
  }

  .logout-btn svg {
    flex-shrink: 0;
  }

  .admin-nav {
    background: white;
    border-bottom: 1px solid #e2e8f0;
    padding: 0 2rem;
    max-width: 1400px;
    margin: 0 auto;
  }

  .nav-tabs {
    display: flex;
    gap: 0.5rem;
    overflow-x: auto;
  }

  .nav-tab {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 1rem 1.5rem;
    background: none;
    border: none;
    border-bottom: 3px solid transparent;
    cursor: pointer;
    font-size: 0.9rem;
    color: #64748b;
    transition: all 0.2s;
    white-space: nowrap;
  }

  .nav-tab:hover {
    color: #1e293b;
    background: #f8fafc;
  }

  .nav-tab.active {
    color: #3b82f6;
    border-bottom-color: #3b82f6;
    background: #eff6ff;
  }
  .admin-content {
    padding: 2rem;
    max-width: 1400px;
    margin: 0 auto;
  }

  @media (max-width: 768px) {
    .header-content {
      padding: 1rem;
      flex-direction: column;
      gap: 1rem;
      align-items: flex-start;
    }
    .admin-nav,
    .admin-content {
      padding: 1rem;
    }

    .nav-tabs {
      padding: 0;
    }

    .nav-tab {
      padding: 0.75rem 1rem;
    }

    .tab-label {
      display: none;
    }
  }
</style>

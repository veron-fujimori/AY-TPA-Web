<script lang="ts">
  import { onMount } from "svelte";

  interface User {
    id: string;
    name: string;
    username: string;
    email: string;
    isVerified: boolean;
    isAdmin: boolean;
    isBanned: boolean;
    profilePicture: string;
    createdAt: string;
    followerCount?: number;
    followingCount?: number;
  }
  let users: User[] = [];
  let filteredUsers: User[] = [];
  let searchTerm = "";
  let selectedFilter = "all";
  let isLoading = false;
  let currentPage = 1;
  const itemsPerPage = 10;
  let searchTimeout: ReturnType<typeof setTimeout>;
  let lastSearchTerm = "";
  let lastSelectedFilter = "all";

  onMount(() => {
    loadUsers();
  });

  function onSearchTermChange(term: string) {
    if (term !== lastSearchTerm) {
      lastSearchTerm = term;
      if (searchTimeout) clearTimeout(searchTimeout);
      searchTimeout = setTimeout(() => {
        currentPage = 1;
        loadUsers();
      }, 500);
    }
  }

  function onSelectedFilterChange(filter: string) {
    if (filter !== lastSelectedFilter) {
      lastSelectedFilter = filter;
      currentPage = 1;
      loadUsers();
    }
  }

  $: filteredUsers = users.filter((user) => {
    if (searchTerm) {
      const searchLower = searchTerm.toLowerCase();
      const matchesName = user.name?.toLowerCase().includes(searchLower);
      const matchesUsername = user.username
        ?.toLowerCase()
        .includes(searchLower);
      const matchesEmail = user.email?.toLowerCase().includes(searchLower);
      if (!matchesName && !matchesUsername && !matchesEmail) {
        return false;
      }
    }

    if (selectedFilter === "banned") {
      return user.isBanned === true;
    } else if (selectedFilter === "active") {
      return user.isBanned !== true;
    }

    return true;
  });

  $: paginatedUsers = filteredUsers.slice(
    (currentPage - 1) * itemsPerPage,
    currentPage * itemsPerPage
  );

  $: displayTotalCount = filteredUsers.length;
  async function loadUsers() {
    isLoading = true;
    try {
      const token = localStorage.getItem("accessToken");
      const searchParam = searchTerm.trim()
        ? `&search=${encodeURIComponent(searchTerm.trim())}`
        : "";

      let allUsers: User[] = [];
      let page = 1;
      const limit = 100;

      while (true) {
        const response = await fetch(
          `http://localhost:8000/api/admin/users?page=${page}&limit=${limit}${searchParam}`,
          {
            method: "GET",
            headers: {
              Authorization: `Bearer ${token}`,
              Accept: "application/json",
            },
          }
        );

        if (!response.ok) {
          const errorData = await response.json().catch(() => ({}));
          alert(
            "Failed to load users: " + (errorData.message || "Unknown error")
          );
          return;
        }

        const data = await response.json();
        if (data.status !== "success") {
          alert("Failed to load users: " + (data.message || "Unknown error"));
          return;
        }

        const pageUsers = data.data.users || [];
        allUsers = [...allUsers, ...pageUsers];

        if (pageUsers.length < limit) {
          break;
        }

        page++;

        if (page > 20) {
          break;
        }
      }

      users = allUsers;
      filterUsers();
    } catch {
      alert("An error occurred while loading users. Please try again.");
    } finally {
      isLoading = false;
    }
  }

  function filterUsers() {
    filteredUsers = users.filter((user) => {
      if (selectedFilter === "all") return true;
      if (selectedFilter === "banned") {
        return user.isBanned;
      }
      if (selectedFilter === "active") return !user.isBanned;
      if (selectedFilter === "verified") return user.isVerified;
      if (selectedFilter === "admin") return user.isAdmin;
      return false;
    });
  }
  async function toggleUserBan(userId: string, currentBanStatus: boolean) {
    try {
      const action = currentBanStatus ? "unban" : "ban";

      const token = localStorage.getItem("accessToken");
      const requestOptions: RequestInit = {
        method: "POST",
        headers: {
          Authorization: `Bearer ${token}`,
          "Content-Type": "application/json",
          Accept: "application/json",
        },
      };

      const response = await fetch(
        `http://localhost:8000/api/admin/users/${userId}/${action}`,
        requestOptions
      );

      if (response.ok) {
        const data = await response.json();
        if (data.status === "success") {
          users = users.map((user) =>
            user.id === userId ? { ...user, isBanned: !currentBanStatus } : user
          );
          filterUsers();
          alert(data.data?.message || `User ${action}ned successfully`);
        } else {
          alert(`Failed to ${action} user: ${data.message || "Unknown error"}`);
        }
      } else {
        const errorData = await response.json().catch(() => ({}));
        alert(
          `Failed to ${action} user: ${errorData.message || "Unknown error"}`
        );
      }
    } catch {
      alert("An error occurred while updating user status. Please try again.");
    }
  }
  async function promoteToAdmin(userId: string) {
    try {
      const token = localStorage.getItem("accessToken");
      const response = await fetch(
        `http://localhost:8000/api/admin/users/${userId}/promote`,
        {
          method: "POST",
          headers: {
            Authorization: `Bearer ${token}`,
            "Content-Type": "application/json",
            Accept: "application/json",
          },
        }
      );

      if (response.ok) {
        const data = await response.json();
        if (data.status === "success") {
          users = users.map((user) =>
            user.id === userId ? { ...user, isAdmin: true } : user
          );
          filterUsers();
          alert("User promoted to admin successfully");
        } else {
          alert("Failed to promote user: " + (data.message || "Unknown error"));
        }
      } else {
        const errorData = await response.json().catch(() => ({}));
        alert(
          "Failed to promote user: " + (errorData.message || "Unknown error")
        );
      }
    } catch {
      alert("An error occurred while promoting user. Please try again.");
    }
  }

  function formatDate(dateString: string) {
    return new Date(dateString).toLocaleDateString();
  }
  function nextPage() {
    const maxPage = Math.ceil(filteredUsers.length / itemsPerPage);
    if (currentPage < maxPage) {
      currentPage++;
    }
  }

  function prevPage() {
    if (currentPage > 1) {
      currentPage--;
    }
  }
</script>

<div class="user-management">
  <div class="header">
    <h2>User Management</h2>
    <div class="header-stats">
      <span>Total: {displayTotalCount} users</span>
    </div>
  </div>

  <div class="filters">
    <div class="search-box">
      <input
        type="text"
        placeholder="Search users..."
        bind:value={searchTerm}
        on:input={(e) =>
          onSearchTermChange((e.target as HTMLInputElement).value)}
      />
    </div>

    <select
      bind:value={selectedFilter}
      on:change={(e) =>
        onSelectedFilterChange((e.target as HTMLSelectElement).value)}
    >
      <option value="all">All Users</option>
      <option value="active">Active Users</option>
      <option value="banned">Banned Users</option>
      <option value="verified">Verified Users</option>
      <option value="admin">Admin Users</option>
    </select>
  </div>

  {#if isLoading}
    <div class="loading">Loading users...</div>
  {:else}
    <div class="users-table">
      <table>
        <thead>
          <tr>
            <th>User</th>
            <th>Email</th>
            <th>Status</th>
            <th>Joined</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          {#each paginatedUsers as user (user.id)}
            <tr class:banned={user.isBanned}>
              <td>
                <div class="user-info">
                  <img
                    src={user.profilePicture || "/default-avatar.png"}
                    alt="Avatar"
                    class="avatar"
                  />
                  <div>
                    <div class="user-name">
                      {user.name}
                      {#if user.isVerified}
                        <span class="verified">
                          <svg
                            width="12"
                            height="12"
                            viewBox="0 0 24 24"
                            fill="none"
                            stroke="currentColor"
                            stroke-width="2"
                            stroke-linecap="round"
                            stroke-linejoin="round"
                          >
                            <polyline points="20,6 9,17 4,12"></polyline>
                          </svg>
                        </span>
                      {/if}
                      {#if user.isAdmin}<span class="admin-badge">ADMIN</span
                        >{/if}
                    </div>
                    <div class="username">@{user.username}</div>
                  </div>
                </div>
              </td>
              <td class="email">{user.email}</td>
              <td>
                <span
                  class="status"
                  class:banned={user.isBanned}
                  class:active={!user.isBanned}
                >
                  {user.isBanned ? "Banned" : "Active"}
                </span>
              </td>
              <td class="date">{formatDate(user.createdAt)}</td>
              <td>
                <div class="actions">
                  <button
                    class="btn"
                    type="button"
                    class:ban={!user.isBanned}
                    class:unban={user.isBanned}
                    on:click={() => toggleUserBan(user.id, user.isBanned)}
                  >
                    {user.isBanned ? "Unban" : "Ban"}
                  </button>

                  {#if !user.isAdmin}
                    <button
                      class="btn promote"
                      type="button"
                      on:click={() => promoteToAdmin(user.id)}
                    >
                      Promote to Admin
                    </button>
                  {/if}
                </div>
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
      {#if paginatedUsers.length === 0 && !isLoading}
        <div class="no-data">No users found matching your criteria.</div>
      {/if}
    </div>

    <div class="pagination">
      <button type="button" on:click={prevPage} disabled={currentPage === 1}
        >Previous</button
      >
      <span
        >Page {currentPage} of {Math.ceil(
          displayTotalCount / itemsPerPage
        )}</span
      >
      <button
        type="button"
        on:click={nextPage}
        disabled={currentPage >= Math.ceil(displayTotalCount / itemsPerPage)}
        >Next</button
      >
    </div>
  {/if}
</div>

<style>
  .user-management {
    background: white;
    border-radius: 12px;
    padding: 1.5rem;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  }

  .header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 1.5rem;
  }

  .header h2 {
    margin: 0;
    color: #1e293b;
    font-size: 1.5rem;
  }

  .header-stats {
    color: #64748b;
    font-size: 0.9rem;
  }

  .filters {
    display: flex;
    gap: 1rem;
    margin-bottom: 1.5rem;
    flex-wrap: wrap;
  }

  .search-box {
    flex: 1;
    min-width: 300px;
  }

  .search-box input {
    width: 100%;
    padding: 0.75rem;
    border: 1px solid #e2e8f0;
    border-radius: 8px;
    font-size: 0.9rem;
  }

  .search-box input:focus {
    outline: none;
    border-color: #3b82f6;
    box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.1);
  }

  select {
    padding: 0.75rem;
    border: 1px solid #e2e8f0;
    border-radius: 8px;
    font-size: 0.9rem;
    background: white;
    min-width: 150px;
  }

  .loading {
    text-align: center;
    padding: 2rem;
    color: #64748b;
  }

  .users-table {
    overflow-x: auto;
  }

  table {
    width: 100%;
    border-collapse: collapse;
  }

  th {
    background: #f8fafc;
    padding: 1rem;
    text-align: left;
    font-weight: 600;
    color: #374151;
    border-bottom: 1px solid #e2e8f0;
  }

  td {
    padding: 1rem;
    border-bottom: 1px solid #f1f5f9;
  }

  tr.banned {
    background: #fef2f2;
  }

  .user-info {
    display: flex;
    align-items: center;
    gap: 0.75rem;
  }

  .avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    object-fit: cover;
  }

  .user-name {
    font-weight: 600;
    color: #1e293b;
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .username {
    font-size: 0.8rem;
    color: #64748b;
  }

  .verified {
    color: #10b981;
    font-weight: bold;
  }

  .admin-badge {
    background: #8b5cf6;
    color: white;
    padding: 0.2rem 0.5rem;
    border-radius: 4px;
    font-size: 0.7rem;
    font-weight: 600;
  }

  .email {
    color: #64748b;
    font-size: 0.9rem;
  }

  .status {
    padding: 0.25rem 0.5rem;
    border-radius: 12px;
    font-size: 0.8rem;
    font-weight: 600;
  }

  .status.active {
    background: #dcfce7;
    color: #166534;
  }

  .status.banned {
    background: #fee2e2;
    color: #991b1b;
  }

  .date {
    color: #64748b;
    font-size: 0.9rem;
  }

  .actions {
    display: flex;
    gap: 0.5rem;
  }

  .btn {
    padding: 0.5rem 1rem;
    border: none;
    border-radius: 6px;
    font-size: 0.8rem;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s;
  }

  .btn.ban {
    background: #fee2e2;
    color: #991b1b;
  }

  .btn.ban:hover {
    background: #fecaca;
  }

  .btn.unban {
    background: #dcfce7;
    color: #166534;
  }

  .btn.unban:hover {
    background: #bbf7d0;
  }

  .btn.promote {
    background: #ede9fe;
    color: #7c3aed;
  }

  .btn.promote:hover {
    background: #ddd6fe;
  }

  .no-data {
    text-align: center;
    padding: 2rem;
    color: #64748b;
  }

  .pagination {
    display: flex;
    justify-content: center;
    align-items: center;
    gap: 1rem;
    margin-top: 1.5rem;
  }

  .pagination button {
    padding: 0.5rem 1rem;
    border: 1px solid #e2e8f0;
    background: white;
    border-radius: 6px;
    cursor: pointer;
    font-size: 0.9rem;
  }

  .pagination button:hover:not(:disabled) {
    background: #f8fafc;
  }

  .pagination button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  @media (max-width: 768px) {
    .filters {
      flex-direction: column;
    }

    .search-box {
      min-width: unset;
    }

    .users-table {
      font-size: 0.8rem;
    }

    .actions {
      flex-direction: column;
    }
  }
</style>

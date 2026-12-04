<script lang="ts">
  import { onMount } from "svelte";
  interface Community {
    id: string;
    name: string;
    description: string;
    status: "pending" | "approved" | "rejected";
    creator: {
      id: string;
      name: string;
      username: string;
      email: string;
    };
    createdAt: string;
    created_by?: string;
    created_at?: string;
    banner_url?: string;
    profilePicture?: string;
    creatorName?: string;
    category?: string;
    rules?: string[];
  }
  let pendingCommunities: Community[] = [];
  let isLoading = false;

  onMount(() => {
    loadPendingCommunities();
  });
  async function loadPendingCommunities() {
    isLoading = true;
    try {
      const token = localStorage.getItem("accessToken");
      const response = await fetch(
        "http://localhost:8000/api/admin/communities/pending",
        {
          headers: {
            Authorization: `Bearer ${token}`,
            Accept: "application/json",
          },
        }
      );
      if (response.ok) {
        const data = await response.json();
        if (data.status === "success") {
          pendingCommunities = data.data.communities || [];
        }
      } else {
        await response.json().catch(() => ({}));
      }
    } catch {
      void 0;
    } finally {
      isLoading = false;
    }
  }
  async function approveCommunity(communityId: string) {
    try {
      const token = localStorage.getItem("accessToken");
      const response = await fetch(
        `http://localhost:8000/api/admin/communities/${communityId}/approve`,
        {
          method: "POST",
          headers: {
            Authorization: `Bearer ${token}`,
            Accept: "application/json",
          },
        }
      );
      if (response.ok) {
        const data = await response.json();
        if (data.status === "success") {
          pendingCommunities = pendingCommunities.filter(
            (c) => c.id !== communityId
          );
          alert("Community creation request approved successfully");
        } else {
          alert(
            `Failed to approve community: ${data.message || "Unknown error"}`
          );
        }
      } else {
        const errorData = await response.json().catch(() => ({}));
        alert(
          `Failed to approve community: ${errorData.message || "Unknown error"}`
        );
      }
    } catch {
      alert(
        "An error occurred while approving the community request. Please try again."
      );
    }
  }
  async function rejectCommunity(communityId: string) {
    try {
      const token = localStorage.getItem("accessToken");
      const response = await fetch(
        `http://localhost:8000/api/admin/communities/${communityId}/reject`,
        {
          method: "POST",
          headers: {
            Authorization: `Bearer ${token}`,
            Accept: "application/json",
          },
        }
      );

      if (response.ok) {
        const data = await response.json();
        if (data.status === "success") {
          pendingCommunities = pendingCommunities.filter(
            (c) => c.id !== communityId
          );
          alert("Community creation request rejected successfully");
        } else {
          alert(
            `Failed to reject community: ${data.message || "Unknown error"}`
          );
        }
      } else {
        const errorData = await response.json().catch(() => ({}));
        alert(
          `Failed to reject community: ${errorData.message || "Unknown error"}`
        );
      }
    } catch {
      alert(
        "An error occurred while rejecting the community request. Please try again."
      );
    }
  }
  function formatDate(dateString: string | undefined) {
    if (!dateString) return "N/A";
    return new Date(dateString).toLocaleDateString();
  }
</script>

<div class="community-management">
  <div class="header">
    <h2>Community Creation Requests</h2>
    <div class="header-stats">
      <span>Pending Requests: {pendingCommunities.length}</span>
    </div>
  </div>

  {#if isLoading}
    <div class="loading">Loading community creation requests...</div>
  {:else}
    <div class="communities-list">
      {#each pendingCommunities as community (community.id)}
        <div class="community-card pending">
          <div class="community-header">
            <div class="community-info">
              <div>
                <h3>{community.name}</h3>
                <p class="community-description">{community.description}</p>
                <div class="community-meta">
                  <span
                    >Created by: {community.creator?.name ||
                      community.creatorName ||
                      "Unknown"}</span
                  >
                  <span>•</span>
                  <span>Date: {formatDate(community.createdAt)}</span>
                  {#if community.category}
                    <span>•</span>
                    <span>Category: {community.category}</span>
                  {/if}
                </div>
              </div>
            </div>
            <div class="community-actions">
              <button
                type="button"
                class="btn approve"
                on:click={() => approveCommunity(community.id)}
              >
                Approve
              </button>
              <button
                type="button"
                class="btn reject"
                on:click={() => rejectCommunity(community.id)}
              >
                Reject
              </button>
            </div>
          </div>

          {#if community.rules && community.rules.length > 0}
            <div class="community-rules">
              <h4>Community Rules:</h4>
              <ul>
                {#each community.rules as rule, index (index)}
                  <li>{rule}</li>
                {/each}
              </ul>
            </div>
          {/if}
        </div>
      {/each}
      {#if pendingCommunities.length === 0}
        <div class="no-data">No pending community creation requests.</div>
      {/if}
    </div>
  {/if}
</div>

<style>
  .community-management {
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
    display: flex;
    gap: 1rem;
    color: #64748b;
    font-size: 0.9rem;
  }

  .loading {
    text-align: center;
    padding: 2rem;
    color: #64748b;
  }

  .communities-list {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .community-card {
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 1.5rem;
    transition: all 0.2s;
  }

  .community-card:hover {
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  }
  .community-card.pending {
    border-left: 4px solid #f59e0b;
  }

  .community-header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 1rem;
  }

  .community-info {
    display: flex;
    gap: 1rem;
    flex: 1;
  }

  .community-info h3 {
    margin: 0 0 0.5rem 0;
    color: #1e293b;
    font-size: 1.25rem;
  }

  .community-description {
    margin: 0 0 0.75rem 0;
    color: #64748b;
    font-size: 0.9rem;
    line-height: 1.5;
  }

  .community-meta {
    display: flex;
    gap: 0.5rem;
    font-size: 0.8rem;
    color: #94a3b8;
  }

  .community-actions {
    display: flex;
    gap: 0.5rem;
  }

  .btn {
    padding: 0.5rem 1rem;
    border: none;
    border-radius: 6px;
    font-size: 0.9rem;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s;
  }

  .btn.approve {
    background: #dcfce7;
    color: #166534;
  }

  .btn.approve:hover {
    background: #bbf7d0;
  }

  .btn.reject {
    background: #fee2e2;
    color: #991b1b;
  }

  .btn.reject:hover {
    background: #fecaca;
  }

  .community-rules {
    margin-top: 1rem;
    padding-top: 1rem;
    border-top: 1px solid #f1f5f9;
  }

  .community-rules h4 {
    margin: 0 0 0.5rem 0;
    color: #374151;
    font-size: 1rem;
  }

  .community-rules ul {
    margin: 0;
    padding-left: 1.5rem;
  }

  .community-rules li {
    margin-bottom: 0.25rem;
    color: #64748b;
    font-size: 0.9rem;
  }

  .no-data {
    text-align: center;
    padding: 2rem;
    color: #64748b;
  }

  @media (max-width: 768px) {
    .community-header {
      flex-direction: column;
      align-items: stretch;
    }

    .community-info {
      flex-direction: column;
      text-align: center;
    }

    .community-actions {
      justify-content: center;
    }
    .header {
      flex-direction: column;
      align-items: flex-start;
      gap: 1rem;
    }
  }
</style>

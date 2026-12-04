<script lang="ts">
  import { onMount } from "svelte";
  interface UserInfo {
    id: string;
    name: string;
    username: string;
    email: string;
    profilePicture?: string;
    isVerified?: boolean;
  }
  interface PremiumRequest {
    id: string;
    status: string;
    user: UserInfo;
    national_identity_number: string;
    reason: string;
    face_picture_url: string;
    admin_notes: string;
    created_at: string;
    reviewed_at?: string;
    reviewer?: UserInfo;
  }
  let premiumRequests: PremiumRequest[] = [];
  let isLoading = false;
  let selectedStatus = "";
  let totalCount = 0;

  onMount(() => {
    loadPremiumRequests();
  });

  async function loadPremiumRequests() {
    isLoading = true;
    try {
      const token = localStorage.getItem("accessToken");
      const params = new URLSearchParams();
      if (selectedStatus) {
        params.append("status", selectedStatus);
      }

      const response = await fetch(
        `http://localhost:8000/api/admin/premium/requests?${params}`,
        {
          method: "GET",
          headers: {
            Authorization: `Bearer ${token}`,
            Accept: "application/json",
          },
        }
      );
      if (response.ok) {
        const data = await response.json();
        if (data.status === "success") {
          premiumRequests = data.data.requests || [];
          totalCount = data.data.total_count || 0;
        }
      }
    } catch {
      alert("Error load premium request");
    } finally {
      isLoading = false;
    }
  }
  async function updateRequestStatus(
    requestId: string,
    status: "approved" | "rejected"
  ) {
    try {
      const token = localStorage.getItem("accessToken");
      const response = await fetch(
        `http://localhost:8000/api/admin/premium/requests/${requestId}/status`,
        {
          method: "POST",
          headers: {
            Authorization: `Bearer ${token}`,
            Accept: "application/json",
            "Content-Type": "application/json",
          },
          body: JSON.stringify({
            status,
            reason:
              status === "rejected"
                ? "Request rejected by admin"
                : "Request approved by admin",
          }),
        }
      );
      if (response.ok) {
        const data = await response.json();
        if (data.status === "success") {
          await loadPremiumRequests();
          alert(`Premium request ${status} successfully!`);
        }
      } else {
        alert("Failed to update request status");
      }
    } catch {
      alert("Error updating request status");
    }
  }
  function handleApprove(requestId: string) {
    updateRequestStatus(requestId, "approved");
  }

  function handleReject(requestId: string) {
    updateRequestStatus(requestId, "rejected");
  }
  function formatDate(dateString: string) {
    return new Date(dateString).toLocaleDateString("en-US", {
      year: "numeric",
      month: "short",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
  }
</script>

<div class="premium-management">
  <div class="header">
    <h2>Premium Requests</h2>
    <div class="header-controls">
      <div class="filter-section">
        <label for="status-filter">Filter by Status:</label>
        <select
          id="status-filter"
          bind:value={selectedStatus}
          on:change={loadPremiumRequests}
          class="status-filter"
        >
          <option value="">All Statuses</option>
          <option value="pending_review">Pending Review</option>
          <option value="approved">Approved</option>
          <option value="rejected">Rejected</option>
        </select>
      </div>
      <div class="header-stats">
        <span>Total Requests: {totalCount}</span>
      </div>
    </div>
  </div>

  {#if isLoading}
    <div class="loading">Loading premium requests...</div>
  {:else}
    <div class="requests-list">
      {#each premiumRequests as request (request.id)}
        <div class="request-card">
          <div class="request-header">
            <div class="user-info">
              <img
                src={request.user?.profilePicture || "/default-avatar.png"}
                alt="User"
                class="user-avatar"
              />
              <div class="user-details">
                <div class="user-name">
                  {request.user?.name || "Unknown User"}
                  {#if request.user?.isVerified}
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
                </div>
                <div class="user-username">
                  @{request.user?.username || "unknown"}
                </div>
                <div class="user-email">
                  {request.user?.email || "No email"}
                </div>
              </div>
            </div>

            <div class="request-meta">
              <div class="request-status">
                <span class="status-badge status-{request.status}">
                  {request.status.replace("_", " ")}
                </span>
              </div>
              <div class="request-date">
                <span>Submitted: {formatDate(request.created_at)}</span>
                {#if request.reviewed_at}
                  <span>Reviewed: {formatDate(request.reviewed_at)}</span>
                {/if}
              </div>
            </div>
          </div>

          <div class="request-content">
            {#if request.reason}
              <div class="request-reason">
                <h4>Request Reason</h4>
                <div class="reason-text">
                  {request.reason}
                </div>
              </div>
            {/if}
            {#if request.face_picture_url}
              <div class="face-picture-section">
                <h4>Face Picture</h4>
                <button
                  class="face-picture-button"
                  type="button"
                  on:click={() =>
                    window.open(request.face_picture_url, "_blank")}
                  aria-label="View face verification picture in new tab"
                >
                  <img
                    src={request.face_picture_url}
                    alt="Face verification"
                    class="face-picture"
                  />
                </button>
              </div>
            {/if}

            {#if request.admin_notes}
              <div class="admin-notes">
                <h4>Admin Notes</h4>
                <div class="notes-text">
                  {request.admin_notes}
                </div>
              </div>
            {/if}
          </div>

          {#if request.status === "pending_review"}
            <div class="request-actions">
              <button
                class="btn approve"
                type="button"
                on:click={() => handleApprove(request.id)}
              >
                Accept Request
              </button>

              <button
                class="btn reject"
                type="button"
                on:click={() => handleReject(request.id)}
              >
                Reject Request
              </button>
            </div>
          {:else}
            <div class="request-processed">
              <span>This request has been {request.status}</span>
              {#if request.reviewer}
                <span class="reviewer-info">by {request.reviewer.name}</span>
              {/if}
            </div>
          {/if}
        </div>
      {/each}
      {#if premiumRequests.length === 0}
        <div class="no-data">No premium requests found.</div>
      {/if}
    </div>
  {/if}
</div>

<style>
  .premium-management {
    background: white;
    border-radius: 12px;
    padding: 1.5rem;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  }
  .header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    margin-bottom: 1.5rem;
    flex-wrap: wrap;
    gap: 1rem;
  }

  .header h2 {
    margin: 0;
    color: #1e293b;
    font-size: 1.5rem;
  }

  .header-controls {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    align-items: flex-end;
  }

  .filter-section {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .filter-section label {
    font-size: 0.9rem;
    color: #64748b;
  }

  .status-filter {
    padding: 0.5rem;
    border: 1px solid #e2e8f0;
    border-radius: 6px;
    background: white;
    font-size: 0.9rem;
  }

  .header-stats {
    color: #64748b;
    font-size: 0.9rem;
  }

  .loading {
    text-align: center;
    padding: 2rem;
    color: #64748b;
  }

  .requests-list {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }
  .request-card {
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 1.5rem;
    transition: all 0.2s;
    border-left: 4px solid #f59e0b;
    background: linear-gradient(135deg, #fffbeb 0%, #ffffff 100%);
  }
  .request-header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    margin-bottom: 1rem;
    flex-wrap: wrap;
    gap: 1rem;
  }

  .user-info {
    display: flex;
    gap: 1rem;
  }

  .user-avatar {
    width: 60px;
    height: 60px;
    border-radius: 50%;
    object-fit: cover;
  }

  .user-details {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
  }

  .user-name {
    font-weight: 600;
    color: #1e293b;
    font-size: 1.1rem;
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .verified {
    color: #10b981;
    font-weight: bold;
  }

  .user-username {
    color: #64748b;
    font-size: 0.9rem;
  }

  .user-email {
    color: #94a3b8;
    font-size: 0.8rem;
  }

  .request-meta {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: 0.5rem;
  }
  .status-badge {
    padding: 0.25rem 0.75rem;
    border-radius: 9999px;
    font-size: 0.75rem;
    font-weight: 600;
    text-transform: capitalize;
  }

  .status-badge.status-pending_review {
    background: #fef3c7;
    color: #92400e;
  }

  .status-badge.status-approved {
    background: #dcfce7;
    color: #166534;
  }

  .status-badge.status-rejected {
    background: #fee2e2;
    color: #991b1b;
  }

  .request-date {
    color: #64748b;
    font-size: 0.8rem;
    text-align: right;
  }

  .request-date span {
    display: block;
    margin-bottom: 0.25rem;
  }

  .request-content {
    margin-bottom: 1rem;
  }

  .face-picture-section {
    margin-bottom: 1rem;
  }

  .face-picture-section h4 {
    margin: 0 0 0.5rem 0;
    color: #374151;
    font-size: 0.9rem;
  }

  .face-picture {
    max-width: 200px;
    max-height: 200px;
    border-radius: 8px;
    cursor: pointer;
    border: 2px solid #e5e7eb;
    transition: all 0.2s;
  }

  .face-picture:hover {
    border-color: #3b82f6;
    transform: scale(1.02);
  }

  .face-picture-button {
    background: none;
    border: none;
    padding: 0;
    cursor: pointer;
    border-radius: 8px;
    overflow: hidden;
  }

  .face-picture-button:focus {
    outline: 2px solid #3b82f6;
    outline-offset: 2px;
  }

  .admin-notes {
    margin-bottom: 1rem;
  }

  .admin-notes h4 {
    margin: 0 0 0.5rem 0;
    color: #374151;
    font-size: 0.9rem;
  }

  .notes-text {
    background: #fef3c7;
    padding: 1rem;
    border-radius: 8px;
    color: #92400e;
    line-height: 1.5;
    font-size: 0.9rem;
    border-left: 4px solid #f59e0b;
  }

  .request-processed {
    background: #f8fafc;
    padding: 1rem;
    border-radius: 8px;
    text-align: center;
    color: #64748b;
    font-style: italic;
  }

  .reviewer-info {
    font-weight: 600;
    color: #475569;
  }

  .request-reason {
    margin-bottom: 1rem;
  }

  .request-reason h4 {
    margin: 0 0 0.5rem 0;
    color: #374151;
    font-size: 0.9rem;
  }

  .reason-text {
    background: #f8fafc;
    padding: 1rem;
    border-radius: 8px;
    color: #475569;
    line-height: 1.5;
    font-size: 0.9rem;
  }

  .request-actions {
    display: flex;
    gap: 1rem;
  }

  .btn {
    padding: 0.75rem 1.5rem;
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

  .no-data {
    text-align: center;
    padding: 2rem;
    color: #64748b;
  }

  @media (max-width: 768px) {
    .header {
      flex-direction: column;
      align-items: flex-start;
      gap: 1rem;
    }
    .request-header {
      flex-direction: column;
      gap: 1rem;
    }

    .request-actions {
      flex-direction: column;
    }
  }
</style>

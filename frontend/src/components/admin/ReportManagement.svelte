<script lang="ts">
  import { onMount } from "svelte";
  interface UserInfo {
    id: string;
    name: string;
    username: string;
    email: string;
    profilePicture?: string;
  }
  interface Report {
    id: string;
    reportType: string;
    description: string;
    status:
      | "pending"
      | "reviewed"
      | "dismissed"
      | "actioned"
      | "accepted"
      | "rejected";
    reportedBy: UserInfo;
    targetUser: UserInfo;
    createdAt: string;
    reviewedAt?: string;
    adminNotes?: string;
  }

  let reports: Report[] = [];
  let filteredReports: Report[] = [];
  let selectedFilter = "pending";
  let isLoading = false;
  onMount(() => {
    loadReports();
  });

  $: filteredReports = reports.filter((report) => {
    if (selectedFilter === "all") return true;
    return report.status === selectedFilter;
  });

  async function loadReports() {
    isLoading = true;
    try {
      const token = localStorage.getItem("accessToken");
      const response = await fetch("http://localhost:8000/api/admin/reports", {
        method: "GET",
        headers: {
          Authorization: `Bearer ${token}`,
          Accept: "application/json",
        },
      });

      if (response.ok) {
        const data = await response.json();
        if (data.status === "success") {
          reports = data.data.reports || [];
        }
      } else {
        alert("Failed to load reports");
      }
    } catch {
      alert("Error loading reports");
    } finally {
      isLoading = false;
    }
  }

  async function updateReportStatus(
    reportId: string,
    status: "reviewed" | "dismissed" | "actioned" | "accepted" | "rejected",
    adminNotes?: string
  ) {
    try {
      const token = localStorage.getItem("accessToken");
      const response = await fetch(
        `http://localhost:8000/api/admin/reports/${reportId}/status`,
        {
          method: "POST",
          headers: {
            Authorization: `Bearer ${token}`,
            Accept: "application/json",
            "Content-Type": "application/json",
          },
          body: JSON.stringify({
            status,
            adminNotes: adminNotes || "",
          }),
        }
      );

      if (response.ok) {
        const data = await response.json();
        if (data.status === "success") {
          reports = reports.map((report) =>
            report.id === reportId ? { ...report, status, adminNotes } : report
          );
        }
      } else {
        alert("Failed to update report");
      }
    } catch {
      alert("Error updating report status");
    }
  }

  function getReportTypeLabel(type: string | undefined): string {
    if (!type) return "Unknown";
    const typeMap: Record<string, string> = {
      harassment: "Harassment",
      spam: "Spam",
      inappropriate_content: "Inappropriate Content",
      hate_speech: "Hate Speech",
      violence: "Violence",
      other: "Other",
    };
    return typeMap[type] || type;
  }
  function formatDate(dateString: string) {
    return new Date(dateString).toLocaleDateString();
  }
</script>

<div class="report-management">
  <div class="header">
    <h2>Report Management</h2>
    <div class="header-stats">
      <span>Total: {reports.length} reports</span>
      <span
        >Pending: {reports.filter((r) => r.status === "pending").length}</span
      >
    </div>
  </div>
  <div class="filters">
    <select bind:value={selectedFilter}>
      <option value="all">All Reports</option>
      <option value="pending">Pending Reports</option>
      <option value="reviewed">Reviewed Reports</option>
      <option value="actioned">Actioned Reports</option>
      <option value="dismissed">Dismissed Reports</option>
    </select>
  </div>

  {#if isLoading}
    <div class="loading">Loading reports...</div>
  {:else}
    <div class="reports-list">
      {#each filteredReports as report (report.id)}
        <div class="report-card">
          <div class="report-header">
            <div class="report-info">
              <div class="report-type">
                <span class="type-badge"
                  >{getReportTypeLabel(report.reportType)}</span
                >
              </div>
              <div class="report-meta">
                <span
                  >Reported by: {report.reportedBy.name ||
                    report.reportedBy.username}</span
                >
                <span>•</span>
                <span>Date: {formatDate(report.createdAt)}</span>
                <span>•</span>
                <span
                  >Status: <span
                    class="status-{report.status?.toLowerCase() || "default"}"
                    >{report.status}</span
                  ></span
                >
              </div>
            </div>
          </div>
          <div class="report-content">
            <div class="report-description">
              <h4>Description:</h4>
              <p>{report.description}</p>
            </div>

            <div class="reported-user">
              <h4>Reported User:</h4>
              <div class="user-info">
                <div>
                  <div class="target-name">
                    {report.targetUser?.name || "Unknown User"}
                  </div>
                  <div class="target-username">
                    @{report.targetUser?.username || "unknown"}
                  </div>
                  <div class="target-email">
                    {report.targetUser?.email || "No email"}
                  </div>
                </div>
              </div>
            </div>

            {#if report.adminNotes}
              <div class="admin-notes">
                <h4>Admin Notes:</h4>
                <p>{report.adminNotes}</p>
              </div>
            {/if}
          </div>
          {#if report.status === "pending"}
            <div class="report-actions">
              <button
                type="button"
                class="btn accept"
                on:click={() =>
                  updateReportStatus(
                    report.id,
                    "accepted",
                    "Report accepted - user banned and appropriate action taken"
                  )}
              >
                Accept Report
              </button>

              <button
                type="button"
                class="btn dismiss"
                on:click={() =>
                  updateReportStatus(
                    report.id,
                    "rejected",
                    "Report rejected - no action needed"
                  )}
              >
                Reject Report
              </button>

              <button
                type="button"
                class="btn review"
                on:click={() =>
                  updateReportStatus(
                    report.id,
                    "reviewed",
                    "Report reviewed by admin"
                  )}
              >
                Mark as Reviewed
              </button>
            </div>
          {/if}
        </div>
      {/each}

      {#if filteredReports.length === 0}
        <div class="no-data">No reports found for the selected filter.</div>
      {/if}
    </div>
  {/if}
</div>

<style>
  .report-management {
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

  .filters {
    margin-bottom: 1.5rem;
  }

  select {
    padding: 0.75rem;
    border: 1px solid #e2e8f0;
    border-radius: 8px;
    font-size: 0.9rem;
    background: white;
    min-width: 200px;
  }

  .loading {
    text-align: center;
    padding: 2rem;
    color: #64748b;
  }

  .reports-list {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .report-card {
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 1.5rem;
    transition: all 0.2s;
  }

  .report-card:hover {
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  }

  .report-header {
    margin-bottom: 1rem;
  }

  .report-type {
    display: flex;
    gap: 0.5rem;
    margin-bottom: 0.5rem;
  }

  .type-badge {
    background: #eff6ff;
    color: #1d4ed8;
    padding: 0.25rem 0.75rem;
    border-radius: 12px;
    font-size: 0.8rem;
    font-weight: 600;
  }

  .report-meta {
    display: flex;
    gap: 0.5rem;
    font-size: 0.8rem;
    color: #94a3b8;
  }

  .report-content {
    margin-bottom: 1.5rem;
  }
  .user-info {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 1rem;
    background: #f8fafc;
    border-radius: 8px;
  }

  .target-name {
    font-weight: 600;
    color: #1e293b;
  }
  .target-username {
    font-size: 0.8rem;
    color: #64748b;
  }

  .target-email {
    font-size: 0.75rem;
    color: #64748b;
    margin-top: 0.25rem;
  }

  .admin-notes {
    margin-top: 1rem;
    padding: 0.75rem;
    background: #fef3c7;
    border-radius: 6px;
  }

  .admin-notes h4 {
    margin: 0 0 0.5rem 0;
    color: #92400e;
    font-size: 0.9rem;
  }

  .admin-notes p {
    margin: 0;
    color: #92400e;
    font-size: 0.8rem;
  }

  .report-actions {
    display: flex;
    gap: 0.75rem;
    flex-wrap: wrap;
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
  .btn.review {
    background: #dbeafe;
    color: #1e40af;
  }

  .btn.review:hover {
    background: #bfdbfe;
  }
  .btn.accept {
    background: #dcfce7;
    color: #166534;
  }

  .btn.accept:hover {
    background: #bbf7d0;
  }

  .btn.dismiss {
    background: #fee2e2;
    color: #991b1b;
  }

  .btn.dismiss:hover {
    background: #fecaca;
  }
  .no-data {
    text-align: center;
    padding: 2rem;
    color: #64748b;
  }

  .status-pending {
    color: #f59e0b;
  }

  .status-reviewed {
    color: #3b82f6;
  }

  .status-actioned {
    color: #10b981;
  }

  .status-dismissed {
    color: #64748b;
  }

  .status-default {
    color: #64748b;
  }

  @media (max-width: 768px) {
    .header {
      flex-direction: column;
      align-items: flex-start;
      gap: 1rem;
    }

    .report-actions {
      flex-direction: column;
    }

    .btn {
      text-align: center;
    }
  }
</style>

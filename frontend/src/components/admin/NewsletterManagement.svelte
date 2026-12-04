<script lang="ts">
  import { onMount } from "svelte";
  interface User {
    id: string;
    name: string;
    username: string;
    email: string;
    profilePicture?: string;
    isVerified: boolean;
    subscribedAt?: string;
    createdAt: string;
  }

  let subscribedUsers: User[] = [];
  let isLoading = false;
  let isSending = false;
  let activeTab = "compose";

  let newsletter = {
    subject: "",
    content: "",
    isHtml: false,
  };

  onMount(() => {
    loadSubscribedUsers();
  });
  async function loadSubscribedUsers() {
    isLoading = true;
    try {
      const token = localStorage.getItem("accessToken");
      const response = await fetch(
        "http://localhost:8000/api/admin/newsletter/subscribers?page=1&limit=100",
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
          subscribedUsers = (data.data?.users || []).map((user: User) => ({
            id: user.id,
            name: user.name,
            username: user.username,
            email: user.email,
            profilePicture: user.profilePicture,
            isVerified: user.isVerified,
            createdAt: user.createdAt,
          }));
        }
      } else {
        await response.json().catch(() => ({}));
      }
    } catch {
      alert("error loading subscribed users");
    } finally {
      isLoading = false;
    }
  }

  async function sendNewsletter() {
    if (!newsletter.subject.trim() || !newsletter.content.trim()) {
      alert("Please fill in both subject and content");
      return;
    }

    isSending = true;
    try {
      const token = localStorage.getItem("accessToken");
      const response = await fetch(
        "http://localhost:8000/api/admin/newsletter/send",
        {
          method: "POST",
          headers: {
            Authorization: `Bearer ${token}`,
            Accept: "application/json",
            "Content-Type": "application/json",
          },
          body: JSON.stringify({
            subject: newsletter.subject,
            content: newsletter.content,
            isHtml: newsletter.isHtml,
          }),
        }
      );
      if (response.ok) {
        const result = await response.json();
        if (result.status === "success") {
          alert(
            `Newsletter sent to ${result.data?.recipientsCount || subscribedUsers.length} subscribers successfully!`
          );

          newsletter = { subject: "", content: "", isHtml: false };
        } else {
          alert(
            `Failed to send newsletter: ${result.message || "Unknown error"}`
          );
        }
      } else {
        const error = await response.json();
        alert(`Failed to send newsletter: ${error.message || "Unknown error"}`);
      }
    } catch {
      alert("Error sending newsletter. Please try again.");
    } finally {
      isSending = false;
    }
  }
  function formatDate(dateString: string) {
    return new Date(dateString).toLocaleDateString();
  }

  function previewNewsletter() {
    if (!newsletter.content.trim()) {
      alert("Please enter newsletter content first");
      return;
    }

    const previewWindow = window.open(
      "",
      "_blank",
      "width=600,height=800,scrollbars=yes"
    );
    if (!previewWindow) {
      alert("Failed to open preview window. Please check your popup blocker.");
      return;
    }

    const content = newsletter.isHtml
      ? newsletter.content
      : newsletter.content.replace(/\n/g, "<br>");

    previewWindow.document.write(`
      <!DOCTYPE html>
      <html>
      <head>
        <title>Newsletter Preview: ${newsletter.subject}</title>
        <style>
          body { font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto; padding: 20px; }
          .preview-header { background: #f8fafc; padding: 15px; border-radius: 8px; margin-bottom: 20px; }
          .preview-content { line-height: 1.6; }
        </style>
      </head>
      <body>
        <div class="preview-header">
          <h3>Preview: ${newsletter.subject}</h3>
          <p><strong>Recipients:</strong> ${subscribedUsers.length} subscribed users</p>
        </div>
        <div class="preview-content">
          ${content}
        </div>
      </body>
      </html>
    `);
    previewWindow.document.close();
  }
</script>

<div class="newsletter-management">
  <div class="header">
    <h2>Newsletter Management</h2>
    <div class="header-stats">
      <span>Subscribers: {subscribedUsers.length}</span>
    </div>
  </div>

  <div class="tabs">
    <button
      type="button"
      class="tab"
      class:active={activeTab === "compose"}
      on:click={() => (activeTab = "compose")}
    >
      Compose Newsletter
    </button>
    <button
      type="button"
      class="tab"
      class:active={activeTab === "subscribers"}
      on:click={() => (activeTab = "subscribers")}
    >
      Subscribers ({subscribedUsers.length})
    </button>
  </div>

  {#if activeTab === "compose"}
    <div class="compose-section">
      <div class="newsletter-form">
        <div class="form-group">
          <label for="subject">Subject *</label>
          <input
            id="subject"
            type="text"
            bind:value={newsletter.subject}
            placeholder="Enter newsletter subject"
            required
          />
        </div>

        <div class="form-group">
          <label for="content">Content *</label>
          <div class="content-options">
            <label class="checkbox-label">
              <input type="checkbox" bind:checked={newsletter.isHtml} />
              HTML Content
            </label>
          </div>
          <textarea
            id="content"
            bind:value={newsletter.content}
            placeholder={newsletter.isHtml
              ? "Enter HTML content...\n\nExample:\n<h2>Hello Subscribers!</h2>\n<p>This is your weekly newsletter...</p>"
              : "Enter newsletter content...\n\nExample:\nHello Subscribers!\n\nThis is your weekly newsletter with updates about our platform..."}
            rows="15"
            required
          ></textarea>
          <div class="content-help">
            {#if newsletter.isHtml}
              <span
                >You can use HTML tags for formatting. Preview before sending.</span
              >
            {:else}
              <span>Plain text content. Line breaks will be preserved.</span>
            {/if}
          </div>
        </div>

        <div class="form-actions">
          <button
            type="button"
            class="btn preview"
            on:click={previewNewsletter}
            disabled={!newsletter.content.trim()}
          >
            Preview
          </button>
          <button
            type="button"
            class="btn send"
            on:click={sendNewsletter}
            disabled={isSending ||
              !newsletter.subject.trim() ||
              !newsletter.content.trim()}
          >
            {#if isSending}
              Sending...
            {:else}
              Send to {subscribedUsers.length} Subscribers
            {/if}
          </button>
        </div>
      </div>

      <div class="send-info">
        <h3>
          <svg
            width="18"
            height="18"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
            class="inline-icon"
          >
            <path
              d="M4 4h16c1.1 0 2 .9 2 2v12c0 1.1-.9 2-2 2H4c-1.1 0-2-.9-2-2V6c0-1.1.9-2 2-2z"
            ></path>
            <polyline points="22,6 12,13 2,6"></polyline>
          </svg>
          Email Sending Information
        </h3>
        <ul>
          <li>
            <strong>Recipients:</strong>
            {subscribedUsers.length} subscribed users
          </li>
          <li>
            <strong>Delivery:</strong> Emails will be sent immediately via SMTP
          </li>
          <li><strong>Format:</strong> Professional HTML email template</li>
          <li>
            <strong>Unsubscribe:</strong> Automatic unsubscribe instructions included
          </li>
          <li>
            <strong>Status:</strong> Real-time sending with delivery tracking
          </li>
        </ul>
      </div>
    </div>
  {:else if activeTab === "subscribers"}
    <div class="subscribers-section">
      {#if isLoading}
        <div class="loading">Loading subscribers...</div>
      {:else}
        <div class="subscribers-list">
          <div class="list-header">
            <h3>Newsletter Subscribers</h3>
            <span class="total-count">{subscribedUsers.length} total</span>
          </div>

          <div class="subscribers-table">
            <table>
              <thead>
                <tr>
                  <th>User</th>
                  <th>Email</th>
                  <th>Subscribed Date</th>
                  <th>Status</th>
                </tr>
              </thead>
              <tbody>
                {#each subscribedUsers as user (user.id)}
                  <tr>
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
                          </div>
                          <div class="username">@{user.username}</div>
                        </div>
                      </div>
                    </td>
                    <td class="email">{user.email}</td>
                    <td class="date"
                      >{formatDate(user.subscribedAt || user.createdAt)}</td
                    >
                    <td>
                      <span class="status active">Active</span>
                    </td>
                  </tr>
                {/each}
              </tbody>
            </table>

            {#if subscribedUsers.length === 0}
              <div class="no-data">
                No subscribers found. Users can subscribe to newsletters from
                their profile settings.
              </div>
            {/if}
          </div>
        </div>
      {/if}
    </div>
  {/if}
</div>

<style>
  .newsletter-management {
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

  .tabs {
    display: flex;
    gap: 0.5rem;
    margin-bottom: 1.5rem;
    border-bottom: 1px solid #e2e8f0;
  }

  .tab {
    padding: 0.75rem 1rem;
    background: none;
    border: none;
    border-bottom: 2px solid transparent;
    cursor: pointer;
    font-size: 0.9rem;
    color: #64748b;
    transition: all 0.2s;
  }

  .tab:hover {
    color: #1e293b;
  }

  .tab.active {
    color: #3b82f6;
    border-bottom-color: #3b82f6;
  }

  .compose-section {
    display: grid;
    grid-template-columns: 2fr 1fr;
    gap: 2rem;
  }

  .newsletter-form {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }

  .form-group {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .form-group label {
    font-weight: 600;
    color: #374151;
    font-size: 0.9rem;
  }

  .form-group input,
  .form-group textarea {
    padding: 0.75rem;
    border: 1px solid #e2e8f0;
    border-radius: 8px;
    font-size: 0.9rem;
    font-family: inherit;
  }

  .form-group input:focus,
  .form-group textarea:focus {
    outline: none;
    border-color: #3b82f6;
    box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.1);
  }

  .content-options {
    display: flex;
    gap: 1rem;
    margin-bottom: 0.5rem;
  }

  .checkbox-label {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.9rem;
    color: #64748b;
    cursor: pointer;
  }

  .content-help {
    font-size: 0.8rem;
    color: #64748b;
    font-style: italic;
  }

  .form-actions {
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

  .btn.preview {
    background: #eff6ff;
    color: #1d4ed8;
  }

  .btn.preview:hover:not(:disabled) {
    background: #dbeafe;
  }

  .btn.send {
    background: #dcfce7;
    color: #166534;
  }

  .btn.send:hover:not(:disabled) {
    background: #bbf7d0;
  }

  .btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .send-info {
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 1.5rem;
  }

  .send-info h3 {
    margin: 0 0 1rem 0;
    color: #374151;
    font-size: 1.1rem;
  }

  .send-info ul {
    margin: 0;
    padding-left: 1.5rem;
    color: #64748b;
  }

  .send-info li {
    margin-bottom: 0.5rem;
    line-height: 1.4;
  }
  .subscribers-section {
    width: 100%;
  }

  .list-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 1rem;
  }

  .list-header h3 {
    margin: 0;
    color: #374151;
  }

  .total-count {
    color: #64748b;
    font-size: 0.9rem;
  }

  .subscribers-table {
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

  .user-info {
    display: flex;
    align-items: center;
    gap: 0.75rem;
  }

  .avatar {
    width: 32px;
    height: 32px;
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

  .email {
    color: #64748b;
    font-size: 0.9rem;
  }

  .date {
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

  .inline-icon {
    display: inline;
    margin-right: 8px;
  }

  .loading,
  .no-data {
    text-align: center;
    padding: 2rem;
    color: #64748b;
  }

  @media (max-width: 768px) {
    .compose-section {
      grid-template-columns: 1fr;
    }

    .header {
      flex-direction: column;
      align-items: flex-start;
      gap: 1rem;
    }
    .form-actions {
      flex-direction: column;
    }
  }
</style>

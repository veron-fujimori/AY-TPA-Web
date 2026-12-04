<script lang="ts">
  import { onMount } from "svelte";
  import { navigate, link } from "svelte-routing";
  import { format } from "date-fns";
  import { slide } from "svelte/transition";
  import type { ThreadData } from "@/lib/types/thread";
  import { authStore } from "@/stores/authStore";
  import { notificationStore } from "@/stores/notificationStore";
  import {
    isPreviewModalOpen,
    previewModalImage,
    isReplyModalOpen,
    replyModalTargetThread,
    isSendThreadModalOpen,
    sendThreadModalTarget,
  } from "@/stores/uiStore";
  import AuthenticatedLayout from "@/components/shared/AuthenticatedLayout.svelte";
  import ThreadComponent from "@/components/home/main-side/Thread.svelte";
  import MediaItemComponent from "@/components/profile/MediaItem.svelte";
  import LoadingSkeleton from "@/components/shared/LoadingSkeleton.svelte";
  import EditProfileModal from "@/components/profile/EditProfileModal.svelte";
  import ImagePreviewModal from "@/components/shared/ImagePreviewModal.svelte";
  import CreateReplyModal from "@/components/home/main-side/CreateReplyModal.svelte";
  import SendThreadModal from "@/components/home/main-side/SendThreadModal.svelte";
  import {
    fetchUserProfile,
    followUser,
    unfollowUser,
    blockUser,
    reportUser,
  } from "@/services/profileApi";
  import {
    fetchUserThreads,
    fetchUserReplies,
    fetchUserLikes,
    fetchUserMedia,
  } from "@/services/threadApi";
  interface Profile {
    id: string;
    username: string;
    name: string;
    email?: string;
    bio?: string;
    location?: string;
    website?: string;
    profilePicture?: string;
    bannerImage?: string;
    joinedAt: string;
    followersCount: number;
    followingCount: number;
    isFollowing?: boolean;
    isBlocked?: boolean;
    isPremium?: boolean;
    isVerified?: boolean;
    gender?: string;
    followerCount?: number;
  }
  interface Thread {
    id: string;
    content: string;
    author: {
      id: string;
      username: string;
      name: string;
      profilePicture?: string;
    };
    createdAt: string;
    likesCount: number;
    repliesCount: number;
    isLiked?: boolean;
    mediaUrls?: string[];
    isPinnedByAuthor?: boolean;
  }

  interface MediaItem {
    id: string;
    url: string;
    type: "image" | "video";
    threadId?: string;
    createdAt: string;
  }

  interface Props {
    params?: { username?: string };
  }

  let { params = {} }: Props = $props();

  let username = $state("");
  let profile = $state<Profile | null>(null);
  let isProfileLoading = $state(true);
  let isProfileError = $state(false);
  let isOwnProfile = $derived(
    profile &&
      $authStore?.user &&
      "username" in $authStore.user &&
      typeof $authStore.user.username === "string" &&
      profile.username === ($authStore.user as { username: string }).username
  );
  let joinedDate = $derived(
    profile && profile.joinedAt
      ? format(new Date(profile.joinedAt), "MMMM yyyy")
      : ""
  );

  let activeTab = $state("posts");
  let isContentLoading = $state(false);
  let threads: Thread[] = $state([]);
  let replies: Thread[] = $state([]);
  let likes: Thread[] = $state([]);
  let media: MediaItem[] = $state([]);

  const tabHasMore = $state({
    posts: true,
    replies: true,
    likes: true,
    media: true,
  });
  const tabPageNumbers = $state({
    posts: 1,
    replies: 1,
    likes: 1,
    media: 1,
  });

  let isEditProfileModalOpen = $state(false);
  let isBlockConfirmModalOpen = $state(false);
  let isReportModalOpen = $state(false);
  let reportReason = $state("");
  $effect(() => {
    username = params?.username || "";
  });

  $effect(() => {
    if (username && username !== "undefined") {
      profile = null;
      threads = [];
      replies = [];
      likes = [];
      media = [];
      activeTab = "posts";
      isProfileError = false;

      tabPageNumbers.posts = 1;
      tabPageNumbers.replies = 1;
      tabPageNumbers.likes = 1;
      tabPageNumbers.media = 1;

      tabHasMore.posts = false;
      tabHasMore.replies = false;
      tabHasMore.likes = false;
      tabHasMore.media = false;

      loadProfileData();
    }
  });

  async function loadProfileData() {
    isProfileLoading = true;
    isProfileError = false;

    if (!username || username === "undefined") {
      if ($authStore && $authStore.isAuthenticated && $authStore.user) {
        const currentUsername = $authStore.user.username;
        username = currentUsername;
      } else {
        isProfileError = true;
        isProfileLoading = false;
        return;
      }
    }

    try {
      const response = await fetchUserProfile(username);
      if (response.status === "error") {
        if (response.error.includes("Authentication required")) {
          notificationStore.warning("Please log in to view profiles");
          navigate("/login", { state: { from: `/profile/${username}` } });
          return;
        }
        throw new Error(response.error);
      }

      profile = response;

      loadTabContent(activeTab);
    } catch (error: unknown) {
      isProfileError = true;
      notificationStore.error(
        error instanceof Error ? error.message : "Failed to load profile"
      );
    } finally {
      isProfileLoading = false;
    }
  }

  async function loadTabContent(tab: string, page = 1, append = false) {
    if (!profile) return;

    if (!append) {
      isContentLoading = true;
    }

    try {
      let response: {
        status: string;
        data?: {
          threads?: Thread[];
          replies?: Thread[];
          likes?: Thread[];
          media?: MediaItem[];
          hasMore?: boolean;
        };
        error?: string;
      };
      switch (tab) {
        case "posts":
          response = await fetchUserThreads(username, page);
          if (response.status === "success" && response.data) {
            if (append) {
              threads = [...threads, ...(response.data.threads || [])];
            } else {
              threads = response.data.threads || [];
            }
            tabHasMore.posts = response.data.hasMore || false;
            tabPageNumbers.posts = page;
          } else if (
            response.status === "error" &&
            response.error?.includes("private")
          ) {
            notificationStore.warning(
              "This account is private. Follow to see their posts."
            );
            threads = [];
            tabHasMore.posts = false;
          }
          break;
        case "replies":
          response = await fetchUserReplies(username, page);
          if (response.status === "success" && response.data) {
            if (append) {
              replies = [...replies, ...(response.data.threads || [])];
            } else {
              replies = response.data.threads || [];
            }
            tabHasMore.replies = response.data.hasMore || false;
            tabPageNumbers.replies = page;
          } else if (
            response.status === "error" &&
            response.error?.includes("private")
          ) {
            notificationStore.warning(
              "This account is private. Follow to see their replies."
            );
            replies = [];
            tabHasMore.replies = false;
          }
          break;
        case "likes":
          if (!isOwnProfile) {
            notificationStore.warning("You can only view your own likes.");
            return;
          }
          response = await fetchUserLikes(username, page);
          if (response.status === "success" && response.data) {
            if (append) {
              likes = [...likes, ...(response.data.threads || [])];
            } else {
              likes = response.data.threads || [];
            }
            tabHasMore.likes = response.data.hasMore || false;
            tabPageNumbers.likes = page;
          }
          break;
        case "media":
          response = await fetchUserMedia(username, page);
          if (response.status === "success" && response.data) {
            if (append) {
              media = [...media, ...(response.data.media || [])];
            } else {
              media = response.data.media || [];
            }
            tabHasMore.media = response.data.hasMore || false;
            tabPageNumbers.media = page;
          } else if (
            response.status === "error" &&
            response.error?.includes("private")
          ) {
            notificationStore.warning(
              "This account is private. Follow to see their media."
            );
            media = [];
            tabHasMore.media = false;
          }
          break;
      }
    } catch (error) {
      notificationStore.error(
        `Failed to load ${tab}: ${(error as Error).message}`
      );
    } finally {
      isContentLoading = false;
    }
  }
  function handleTabChange(tab: string) {
    if (tab === activeTab) return;

    if (tab === "likes" && !isOwnProfile) {
      notificationStore.warning("You can only view your own likes.");
      return;
    }

    activeTab = tab;

    if (
      (tab === "posts" && threads.length === 0) ||
      (tab === "replies" && replies.length === 0) ||
      (tab === "likes" && likes.length === 0 && isOwnProfile) ||
      (tab === "media" && media.length === 0)
    ) {
      loadTabContent(tab, 1);
    }
  }

  function loadMore() {
    const currentPage =
      tabPageNumbers[activeTab as keyof typeof tabPageNumbers];
    if (tabHasMore[activeTab as keyof typeof tabHasMore]) {
      loadTabContent(activeTab, currentPage + 1, true);
    }
  }
  function handleProfileUpdate(event: CustomEvent) {
    const updatedProfile = event.detail;
    profile = { ...profile, ...updatedProfile };

    isEditProfileModalOpen = false;

    if (isOwnProfile && $authStore.user) {
      const updatedUser = {
        ...$authStore.user,
        ...updatedProfile,
      };
      authStore.setAuthenticated(updatedUser);
    }

    notificationStore.success("Profile updated successfully");
  }

  async function handlePinToggle(event: CustomEvent) {
    const { threadId, isPinned } = event.detail;

    threads = threads.map((thread) =>
      thread.id === threadId
        ? { ...thread, isPinnedByAuthor: isPinned }
        : thread
    );

    if (isPinned) {
      loadTabContent("posts", 1);
    }
  }

  async function handleReplyPinToggle(event: CustomEvent) {
    const { threadId, isPinned } = event.detail;
    replies = replies.map((reply: Thread) =>
      reply.id === threadId ? { ...reply, isPinnedByAuthor: isPinned } : reply
    );

    if (isPinned) {
      loadTabContent("replies", 1);
    }
  }

  function handleReplyReplied(event: CustomEvent) {
    const { threadId } = event.detail;

    threads = threads.map((thread) => {
      if (thread.id === threadId) {
        return { ...thread, hasReplied: true };
      }
      return thread;
    });

    replies = replies.map((reply: Thread) => {
      if (reply.id === threadId) {
        return { ...reply, hasReplied: true };
      }
      return reply;
    });

    likes = likes.map((like) => {
      if (like.id === threadId) {
        return { ...like, hasReplied: true };
      }
      return like;
    });
  }

  function handleThreadDelete(event: CustomEvent) {
    const threadId = event.detail.threadId;

    threads = threads.filter((t) => t.id !== threadId);
    replies = replies.filter((r) => r.id !== threadId);
    likes = likes.filter((l) => l.id !== threadId);

    media = media.filter((m) => m.threadId !== threadId);

    notificationStore.success("Thread deleted successfully");
  }

  function handleLikeUpdate(event: CustomEvent) {
    const { threadId, isLiked, likeCount } = event.detail;

    threads = threads.map((thread) =>
      thread.id === threadId ? { ...thread, isLiked, likeCount } : thread
    );

    replies = replies.map((reply) =>
      reply.id === threadId ? { ...reply, isLiked, likeCount } : reply
    );

    likes = likes.map((like) =>
      like.id === threadId ? { ...like, isLiked, likeCount } : like
    );
  }

  function handleRepostUpdate(event: CustomEvent) {
    const { threadId, isReposted, repostCount } = event.detail;

    threads = threads.map((thread) =>
      thread.id === threadId ? { ...thread, isReposted, repostCount } : thread
    );

    replies = replies.map((reply) =>
      reply.id === threadId ? { ...reply, isReposted, repostCount } : reply
    );

    likes = likes.map((like) =>
      like.id === threadId ? { ...like, isReposted, repostCount } : like
    );
  }

  function handleBookmarkUpdate(event: CustomEvent) {
    const { threadId, isBookmarked, bookmarkCount } = event.detail;

    threads = threads.map((thread) =>
      thread.id === threadId
        ? { ...thread, isBookmarked, bookmarkCount }
        : thread
    );

    replies = replies.map((reply) =>
      reply.id === threadId ? { ...reply, isBookmarked, bookmarkCount } : reply
    );

    likes = likes.map((like) =>
      like.id === threadId ? { ...like, isBookmarked, bookmarkCount } : like
    );
  }

  function showProfilePicPreview() {
    if (profile?.profilePicture) {
      previewModalImage.set(profile.profilePicture);
      isPreviewModalOpen.set(true);
    }
  }
  function showBannerPreview() {
    if (profile?.bannerImage) {
      previewModalImage.set(profile.bannerImage);
      isPreviewModalOpen.set(true);
    }
  }
  function handleBannerKeydown(event: KeyboardEvent) {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      showBannerPreview();
    }
  }

  function handleProfilePicKeydown(event: KeyboardEvent) {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      showProfilePicPreview();
    }
  }
  function handleMediaClick(event: CustomEvent) {
    const { threadId } = event.detail;
    navigate(`/thread/${threadId}`);
  }

  async function handleFollow() {
    try {
      const response = await followUser(username);
      if (response.status === "success") {
        if (profile) {
          profile = {
            ...profile,
            isFollowing: true,
            followersCount: (profile.followersCount || 0) + 1,
          };
        }
        notificationStore.success(`You are now following @${username}`);

        window.dispatchEvent(
          new CustomEvent("userFollowUpdated", {
            detail: {
              username,
              action: "follow",
              newFollowerCount: profile?.followersCount || 0,
            },
          })
        );

        window.dispatchEvent(new CustomEvent("communityDataRefresh"));
      } else {
        throw new Error(response.error);
      }
    } catch (error: unknown) {
      notificationStore.error(
        "Failed to follow user: " +
          (error instanceof Error ? error.message : "Unknown error")
      );
    }
  }

  async function handleUnfollow() {
    try {
      const response = await unfollowUser(username);
      if (response.status === "success") {
        if (profile) {
          profile = {
            ...profile,
            isFollowing: false,
            followersCount: Math.max(0, (profile.followersCount || 0) - 1),
          };
        }
        notificationStore.success(`You unfollowed @${username}`);

        window.dispatchEvent(
          new CustomEvent("userFollowUpdated", {
            detail: {
              username,
              action: "unfollow",
              newFollowerCount: profile?.followersCount || 0,
            },
          })
        );

        window.dispatchEvent(new CustomEvent("communityDataRefresh"));
      } else {
        throw new Error(response.error);
      }
    } catch (error: unknown) {
      notificationStore.error(
        "Failed to unfollow user: " +
          (error instanceof Error ? error.message : "Unknown error")
      );
    }
  }

  async function handleBlock() {
    try {
      const response = await blockUser(username);
      if (response.status === "success") {
        notificationStore.success(`You have blocked @${username}`);
        isBlockConfirmModalOpen = false;

        navigate("/");
      } else {
        throw new Error(response.error);
      }
    } catch (error: unknown) {
      notificationStore.error(
        "Failed to block user: " +
          (error instanceof Error ? error.message : "Unknown error")
      );
      isBlockConfirmModalOpen = false;
    }
  }

  async function handleReport() {
    try {
      if (!reportReason.trim()) {
        notificationStore.warning("Please provide a reason for reporting");
        return;
      }

      const response = await reportUser(username, reportReason);
      if (response.status === "success") {
        notificationStore.success(`You have reported @${username}`);
        isReportModalOpen = false;
        reportReason = "";
      } else {
        throw new Error(response.error);
      }
    } catch (error: unknown) {
      notificationStore.error(
        "Failed to report user: " +
          (error instanceof Error ? error.message : "Unknown error")
      );
      isReportModalOpen = false;
    }
  }

  function handleReplyModalClose() {
    isReplyModalOpen.set(false);
    replyModalTargetThread.set(null);
  }

  function handleReplyCreatedFromModal(event: CustomEvent) {
    const { parentThreadId } = event.detail;
    window.dispatchEvent(
      new CustomEvent("replyPosted", { detail: { parentThreadId } })
    );
  }

  function handleSendModalClose() {
    isSendThreadModalOpen.set(false);
    sendThreadModalTarget.set(null);
  }
  function handleThreadSentFromModal() {}

  onMount(() => {
    const handleThreadPinned = () => {
      if (activeTab === "posts") {
        loadTabContent("posts", 1);
      }
    };

    window.addEventListener(
      "threadPinned",
      handleThreadPinned as EventListener
    );

    return () => {
      window.removeEventListener(
        "threadPinned",
        handleThreadPinned as EventListener
      );
    };
  });
</script>

<AuthenticatedLayout>
  <div class="profile-page">
    {#if isProfileLoading}
      <div class="profile-loading">
        <LoadingSkeleton variant="thread" />
      </div>
    {:else if isProfileError}
      <div class="profile-error">
        <h2>Gagal memuat profil</h2>
        <p>
          Kami tidak dapat memuat profil ini. Mungkin profil tidak ada atau
          terjadi kesalahan jaringan.
        </p>
        <button type="button" class="retry-button" onclick={loadProfileData}
          >Coba Lagi</button
        >
      </div>
    {:else if profile}
      <div class="profile-container">
        <!-- Profile header section -->
        <div class="profile-header">
          <div
            class="banner-image"
            class:has-banner={profile.bannerImage}
            onclick={showBannerPreview}
            onkeydown={handleBannerKeydown}
            role="button"
            tabindex="0"
            aria-label="View banner image"
          >
            {#if profile.bannerImage}
              <img
                src={profile.bannerImage}
                alt="Profile banner"
                class="banner-img"
              />
            {/if}
          </div>

          <div class="profile-info-container">
            <div class="profile-picture-container">
              <div
                class="profile-picture"
                onclick={showProfilePicPreview}
                onkeydown={handleProfilePicKeydown}
                role="button"
                tabindex="0"
              >
                <img
                  src={profile.profilePicture || "/default-avatar.png"}
                  alt={`${profile.name}'s profile picture`}
                />
              </div>
            </div>
            <div class="profile-actions">
              {#if isOwnProfile}
                <button
                  type="button"
                  class="edit-profile-button"
                  onclick={() => (isEditProfileModalOpen = true)}
                >
                  Edit Profile
                </button>
              {:else}
                <div class="profile-action-buttons">
                  <button
                    type="button"
                    class="follow-button"
                    onclick={profile.isFollowing
                      ? handleUnfollow
                      : handleFollow}
                  >
                    {profile.isFollowing ? "Following" : "Follow"}
                  </button>

                  <div class="more-actions">
                    <button
                      type="button"
                      class="action-button block-button"
                      onclick={() => (isBlockConfirmModalOpen = true)}
                      title="Block User"
                    >
                      <i class="action-icon">🚫</i>
                    </button>

                    <button
                      type="button"
                      class="action-button report-button"
                      onclick={() => (isReportModalOpen = true)}
                      title="Report User"
                    >
                      <i class="action-icon">🏴</i>
                    </button>
                  </div>
                </div>
              {/if}
            </div>

            <div class="profile-details">
              <h1 class="profile-name">
                {profile.name}
                {#if profile.isVerified}
                  <span class="verified-badge">✔️</span>
                {/if}
              </h1>
              <p class="profile-username">@{profile.username}</p>

              {#if profile.bio}
                <p class="profile-bio">{profile.bio}</p>
              {/if}

              <div class="profile-meta">
                {#if profile.gender}
                  <span class="meta-item">
                    <i class="meta-icon">👤</i>
                    {profile.gender}
                  </span>
                {/if}

                <span class="meta-item">
                  <i class="meta-icon">📅</i>
                  Joined {joinedDate}
                </span>
              </div>

              <div class="profile-stats">
                <a
                  href="/profile/{profile.username}/following"
                  class="stat-item"
                  use:link
                >
                  <span class="stat-count">{profile.followingCount || 0}</span>
                  <span class="stat-label">Following</span>
                </a>
                <a
                  href="/profile/{profile.username}/followers"
                  class="stat-item"
                  use:link
                >
                  <span class="stat-count">{profile.followerCount || 0}</span>
                  <span class="stat-label">Followers</span>
                </a>
              </div>
            </div>
          </div>
        </div>
        <!-- Profile tabs section -->
        <div class="profile-tabs">
          <button
            type="button"
            class="tab-button"
            class:active={activeTab === "posts"}
            onclick={() => handleTabChange("posts")}
          >
            Posts
          </button>
          <button
            type="button"
            class="tab-button"
            class:active={activeTab === "replies"}
            onclick={() => handleTabChange("replies")}
          >
            Replies
          </button>
          {#if isOwnProfile}
            <button
              type="button"
              class="tab-button"
              class:active={activeTab === "likes"}
              onclick={() => handleTabChange("likes")}
            >
              Likes
            </button>
          {/if}
          <button
            type="button"
            class="tab-button"
            class:active={activeTab === "media"}
            onclick={() => handleTabChange("media")}
          >
            Media
          </button>
        </div>

        <!-- Tab content section -->
        <div class="tab-content">
          {#if activeTab === "posts"}
            {#if isContentLoading && threads.length === 0}
              <LoadingSkeleton variant="thread" />
              <LoadingSkeleton variant="thread" />
              <LoadingSkeleton variant="thread" />
            {:else if threads.length === 0}
              <div class="empty-state">
                <h3>No posts yet</h3>
                <p>
                  {isOwnProfile ? "You haven't" : `@${username} hasn't`} posted any
                  threads yet.
                </p>
              </div>
            {:else}
              <!-- Pinned posts first, if any -->
              {#each threads.filter((t) => t.isPinnedByAuthor === true) as thread (thread.id)}
                <div
                  class="pinned-thread"
                  transition:slide|local={{ duration: 300 }}
                >
                  <div class="pinned-indicator">
                    <i class="pin-icon">📌</i>
                    <span>Pinned Post</span>
                  </div>
                  <ThreadComponent
                    thread={thread as unknown as ThreadData}
                    showPinOption={!!isOwnProfile}
                    on:pinToggle={handlePinToggle}
                    on:delete={handleThreadDelete}
                    on:replied={handleReplyReplied}
                    on:likeUpdated={handleLikeUpdate}
                    on:repostUpdated={handleRepostUpdate}
                    on:bookmarkUpdated={handleBookmarkUpdate}
                  />
                </div>
              {/each}
              <!-- Other posts -->
              {#each threads.filter((t) => !t.isPinnedByAuthor) as thread (thread.id)}
                <ThreadComponent
                  thread={thread as unknown as ThreadData}
                  showPinOption={!!isOwnProfile}
                  on:pinToggle={handlePinToggle}
                  on:delete={handleThreadDelete}
                  on:replied={handleReplyReplied}
                  on:likeUpdated={handleLikeUpdate}
                  on:repostUpdated={handleRepostUpdate}
                  on:bookmarkUpdated={handleBookmarkUpdate}
                />
              {/each}
            {/if}
          {:else if activeTab === "replies"}
            {#if isContentLoading && replies.length === 0}
              <LoadingSkeleton variant="thread" />
              <LoadingSkeleton variant="thread" />
              <LoadingSkeleton variant="thread" />
            {:else if replies.length === 0}
              <div class="empty-state">
                <h3>No replies yet</h3>
                <p>
                  {isOwnProfile ? "You haven't" : `@${username} hasn't`} replied
                  to any threads yet.
                </p>
              </div>
            {:else}
              <!-- Pinned replies first, if any -->
              {#each replies.filter((r: Thread) => r.isPinnedByAuthor === true) as reply (reply.id)}
                <div
                  class="pinned-reply"
                  transition:slide|local={{ duration: 300 }}
                >
                  <div class="pinned-indicator">
                    <i class="pin-icon">📌</i> <span>Pinned Reply</span>
                  </div>
                  <ThreadComponent
                    thread={reply as unknown as ThreadData}
                    showPinOption={!!isOwnProfile}
                    navigateToParent={true}
                    on:pinToggle={handleReplyPinToggle}
                    on:replied={handleReplyReplied}
                    on:likeUpdated={handleLikeUpdate}
                    on:repostUpdated={handleRepostUpdate}
                    on:bookmarkUpdated={handleBookmarkUpdate}
                  />
                </div>
              {/each}
              <!-- Other replies -->
              {#each replies.filter((r: Thread) => !r.isPinnedByAuthor) as reply (reply.id)}
                <ThreadComponent
                  thread={reply as unknown as ThreadData}
                  showPinOption={!!isOwnProfile}
                  navigateToParent={true}
                  on:pinToggle={handleReplyPinToggle}
                  on:replied={handleReplyReplied}
                  on:likeUpdated={handleLikeUpdate}
                  on:repostUpdated={handleRepostUpdate}
                  on:bookmarkUpdated={handleBookmarkUpdate}
                />
              {/each}
            {/if}
          {:else if activeTab === "likes"}
            {#if isContentLoading && likes.length === 0}
              <LoadingSkeleton variant="thread" />
              <LoadingSkeleton variant="thread" />
              <LoadingSkeleton variant="thread" />
            {:else if likes.length === 0}
              <div class="empty-state">
                <h3>No likes yet</h3>
                <p>
                  {isOwnProfile ? "You haven't" : `@${username} hasn't`} liked any
                  threads yet.
                </p>
              </div>
            {:else}
              {#each likes as thread (thread.id)}
                <ThreadComponent
                  thread={thread as unknown as ThreadData}
                  on:delete={handleThreadDelete}
                  on:replied={handleReplyReplied}
                  on:likeUpdated={handleLikeUpdate}
                  on:repostUpdated={handleRepostUpdate}
                  on:bookmarkUpdated={handleBookmarkUpdate}
                />
              {/each}
            {/if}
          {:else if activeTab === "media"}
            {#if isContentLoading && media.length === 0}
              <LoadingSkeleton variant="simple" />
              <LoadingSkeleton variant="simple" />
              <LoadingSkeleton variant="simple" />
              <LoadingSkeleton variant="simple" />
              <LoadingSkeleton variant="simple" />
              <LoadingSkeleton variant="simple" />
            {:else if media.length === 0}
              <div class="empty-state">
                <h3>No media yet</h3>
                <p>
                  {isOwnProfile ? "You haven't" : `@${username} hasn't`} shared any
                  media yet.
                </p>
              </div>
            {:else}
              <div class="media-grid">
                {#each media as item (item.id)}
                  <MediaItemComponent {item} on:click={handleMediaClick} />
                {/each}
              </div>
            {/if}
          {/if}

          <!-- Load more button -->
          {#if tabHasMore[activeTab as keyof typeof tabHasMore] && !isContentLoading}
            <div class="load-more-container">
              <button type="button" class="load-more-button" onclick={loadMore}>
                Load More
              </button>
            </div>
          {/if}

          <!-- Loading indicator for loadMore -->
          {#if isContentLoading && (threads.length > 0 || replies.length > 0 || likes.length > 0 || media.length > 0)}
            <div class="loading-more">
              <div class="loading-spinner"></div>
            </div>
          {/if}
        </div>
      </div>
    {/if}
  </div>
</AuthenticatedLayout>

<!-- Edit profile modal -->
{#if isEditProfileModalOpen && profile}
  <EditProfileModal
    user={profile}
    isOpen={isEditProfileModalOpen}
    on:close={() => (isEditProfileModalOpen = false)}
    on:update={handleProfileUpdate}
  />
{/if}

<!-- Reply Modal -->
<CreateReplyModal
  isOpen={$isReplyModalOpen}
  targetThreadForReply={$replyModalTargetThread}
  on:close={handleReplyModalClose}
  on:replyCreated={handleReplyCreatedFromModal}
/>

<!-- Send Thread Modal -->
<SendThreadModal
  isOpen={$isSendThreadModalOpen}
  on:close={handleSendModalClose}
  on:sent={handleThreadSentFromModal}
/>

<!-- Image preview modal (imported from shared components) -->
<ImagePreviewModal
  imageType={profile?.bannerImage ? "banner" : "profile"}
  allowUpload={false}
/>

<!-- Block Confirmation Modal -->
{#if isBlockConfirmModalOpen}
  <div class="modal-overlay">
    <div class="modal-container block-confirm-modal">
      <div class="modal-header">
        <h2>Block @{username}?</h2>
        <button
          type="button"
          class="close-button"
          onclick={() => (isBlockConfirmModalOpen = false)}>×</button
        >
      </div>
      <div class="modal-body">
        <p>
          Blocking this user will prevent them from seeing your content and
          interacting with you. You will also not see their content.
        </p>
      </div>
      <div class="modal-footer">
        <button
          type="button"
          class="cancel-button"
          onclick={() => (isBlockConfirmModalOpen = false)}>Cancel</button
        >
        <button type="button" class="block-confirm-button" onclick={handleBlock}
          >Block</button
        >
      </div>
    </div>
  </div>
{/if}

<!-- Report Modal -->
{#if isReportModalOpen}
  <div class="modal-overlay">
    <div class="modal-container report-modal">
      <div class="modal-header">
        <h2>Report @{username}</h2>
        <button
          type="button"
          class="close-button"
          onclick={() => (isReportModalOpen = false)}>×</button
        >
      </div>
      <div class="modal-body">
        <p>Why are you reporting this user?</p>
        <textarea
          bind:value={reportReason}
          placeholder="Please provide a detailed reason..."
          class="report-reason-input"
          rows="4"
        ></textarea>
        <p class="modal-note">
          Your report will be sent to the admin team for review.
        </p>
      </div>
      <div class="modal-footer">
        <button
          type="button"
          class="cancel-button"
          onclick={() => (isReportModalOpen = false)}>Cancel</button
        >
        <button
          type="button"
          class="report-confirm-button"
          onclick={handleReport}>Report</button
        >
      </div>
    </div>
  </div>
{/if}

<style lang="scss">
  @import "../../styles/breakpoints.scss";

  .profile-container {
    display: flex;
    flex-direction: column;
  }

  .profile-loading,
  .profile-error {
    padding: 16px;
    text-align: center;
  }

  .profile-error {
    h2 {
      color: var(--color-danger, #e0245e);
      margin-bottom: 8px;
    }

    p {
      margin-bottom: 16px;
      color: var(--color-text-secondary, #657786);
    }

    .retry-button {
      padding: 8px 16px;
      background-color: var(--color-primary, #1da1f2);
      color: white;
      border: none;
      border-radius: 20px;
      font-weight: 600;
      cursor: pointer;

      &:hover {
        background-color: var(--color-primary-dark, #1a91da);
      }
    }
  }

  .profile-header {
    position: relative;
    .banner-image {
      height: 200px;
      background-size: cover;
      background-position: center;
      background-color: var(--color-background-secondary, #f5f5f5);
      background-image: url("/default-banner.jpg");
      cursor: pointer;
      position: relative;
      overflow: hidden;
      .banner-img {
        width: 100%;
        height: 100%;
        object-fit: cover;
        object-position: center;
      }
    }
  }

  .profile-info-container {
    padding: 0 16px;
    position: relative;
  }

  .profile-picture-container {
    width: 140px;
    height: 140px;
    margin-top: -70px;
    margin-bottom: 16px;
    position: relative;

    .profile-picture {
      width: 100%;
      height: 100%;
      border-radius: 50%;
      border: 4px solid var(--color-background, #ffffff);
      overflow: hidden;
      cursor: pointer;

      img {
        width: 100%;
        height: 100%;
        object-fit: cover;
      }
    }
  }

  .profile-actions {
    position: absolute;
    top: 16px;
    right: 16px;

    button {
      padding: 8px 16px;
      border-radius: 20px;
      font-weight: 600;
      font-size: 14px;
      cursor: pointer;
      transition: background-color 0.2s;
    }

    .edit-profile-button {
      background-color: transparent;
      border: 1px solid var(--border-color, black);
      color: var(--color-text-primary, #eee);

      &:hover {
        background-color: var(--color-background-secondary, #f5f5f5);
      }
    }

    .follow-button {
      background-color: var(--color-text-primary, #14171a);
      color: white;
      border: none;

      &:hover {
        opacity: 0.9;
      }
    }
  }

  .profile-details {
    padding-bottom: 16px;

    .profile-name {
      font-size: 20px;
      font-weight: 800;
      margin: 0;
      display: flex;
      align-items: center;
      gap: 4px;

      .verified-badge {
        color: var(--color-primary, #1da1f2);
        font-size: 16px;
      }
    }

    .profile-username {
      color: var(--color-text-secondary, #657786);
      margin: 4px 0 12px;
    }

    .profile-bio {
      margin-bottom: 12px;
      white-space: pre-line;
    }

    .profile-meta {
      display: flex;
      gap: 16px;
      color: var(--color-text-secondary, #657786);
      font-size: 14px;
      margin-bottom: 16px;

      .meta-item {
        display: flex;
        align-items: center;
        gap: 4px;
      }
    }

    .profile-stats {
      display: flex;
      gap: 20px;

      .stat-item {
        display: flex;
        gap: 4px;
        text-decoration: none;
        color: var(--color-text-secondary, #657786);
        font-size: 14px;

        &:hover {
          text-decoration: underline;
        }

        .stat-count {
          font-weight: 700;
          color: var(--color-text-primary, #14171a);
        }
      }
    }
  }

  .profile-tabs {
    display: flex;
    border-bottom: 1px solid var(--border-color, #eee);

    .tab-button {
      flex: 1;
      padding: 16px 0;
      background: none;
      border: none;
      font-weight: 600;
      color: var(--color-text-secondary, #657786);
      cursor: pointer;
      transition: all 0.2s;
      position: relative;

      &:hover {
        background-color: var(--color-background-secondary, #f5f5f5);
        color: var(--color-text-primary, #14171a);
      }

      &.active {
        color: var(--color-primary, #1da1f2);

        &::after {
          content: "";
          position: absolute;
          bottom: 0;
          left: 0;
          right: 0;
          height: 4px;
          background-color: var(--color-primary, #1da1f2);
          border-radius: 4px 4px 0 0;
        }
      }
    }
  }

  .tab-content {
    min-height: 300px;
  }

  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 64px 16px;
    text-align: center;

    h3 {
      font-size: 20px;
      margin-bottom: 8px;
    }

    p {
      color: var(--color-text-secondary, #657786);
    }
  }

  .pinned-indicator {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 16px;
    font-size: 13px;
    color: var(--color-text-secondary, #657786);

    .pin-icon {
      font-size: 12px;
    }
  }
  .media-grid {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 2px;
    padding: 2px;
    margin-bottom: 16px;

    @media (min-width: 768px) {
      gap: 4px;
      padding: 4px;
    }
  }

  .load-more-container {
    padding: 16px;
    text-align: center;

    .load-more-button {
      padding: 8px 24px;
      background-color: transparent;
      border: 1px solid var(--border-color, #eee);
      border-radius: 20px;
      font-weight: 600;
      color: var(--color-primary, #1da1f2);
      cursor: pointer;
      transition: background-color 0.2s;

      &:hover {
        background-color: var(--color-background-secondary, #f5f5f5);
      }
    }
  }

  .loading-more {
    padding: 20px;
    display: flex;
    justify-content: center;

    .loading-spinner {
      width: 24px;
      height: 24px;
      border: 2px solid var(--color-background-secondary, #f5f5f5);
      border-top: 2px solid var(--color-primary, #1da1f2);
      border-radius: 50%;
      animation: spin 1s linear infinite;
    }
  }

  @keyframes spin {
    0% {
      transform: rotate(0deg);
    }
    100% {
      transform: rotate(360deg);
    }
  }

  /* Profile-specific mobile optimizations */
  @include mobile {
    .profile-header .banner-image {
      height: 150px;
    }

    .profile-picture-container {
      width: 100px !important;
      height: 100px !important;
      margin-top: -50px !important;
    }

    .profile-actions {
      position: static;
      margin-top: 16px;
      text-align: center;

      button {
        width: 100%;
        min-height: 44px;
        font-size: 16px;
        padding: 12px 16px;
      }
    }

    .profile-action-buttons {
      flex-direction: column;
      gap: 12px;
      width: 100%;

      .follow-button {
        order: 1;
        width: 100%;
      }

      .more-actions {
        order: 2;
        justify-content: center;
        width: 100%;
        gap: 16px;

        .action-button {
          width: 44px;
          height: 44px;
          flex-shrink: 0;
        }
      }
    }

    .profile-details {
      text-align: center;

      .profile-name {
        justify-content: center;
        font-size: 18px;
      }

      .profile-username {
        font-size: 14px;
      }

      .profile-bio {
        font-size: 14px;
        line-height: 1.4;
      }

      .profile-meta {
        justify-content: center;
        flex-wrap: wrap;
        gap: 12px;
        font-size: 13px;
      }

      .profile-stats {
        justify-content: center;
        gap: 16px;
      }
    }

    .profile-tabs {
      overflow-x: auto;
      scrollbar-width: none;
      -ms-overflow-style: none;

      &::-webkit-scrollbar {
        display: none;
      }

      .tab-button {
        min-width: 25%;
        white-space: nowrap;
        font-size: 14px;
        padding: 12px 8px;
      }
    }

    .tab-content {
      padding: 0 8px;
    }

    .empty-state {
      padding: 40px 16px;

      h3 {
        font-size: 18px;
      }

      p {
        font-size: 14px;
      }
    }

    .media-grid {
      grid-template-columns: repeat(2, 1fr);
      gap: 1px;
      padding: 1px;
    }

    .load-more-container {
      padding: 12px;

      .load-more-button {
        width: 100%;
        min-height: 44px;
        font-size: 16px;
        padding: 12px 16px;
      }
    }

    .modal-container {
      width: 95%;
      margin: 16px;
    }

    .modal-header h2 {
      font-size: 16px;
    }

    .modal-body {
      padding: 12px;

      p {
        font-size: 14px;
        margin-bottom: 12px;
      }
    }

    .modal-footer {
      padding: 12px;
      flex-direction: column;
      gap: 8px;

      button {
        width: 100%;
        min-height: 44px;
        font-size: 16px;
        padding: 12px 16px;
      }
    }

    .report-reason-input {
      font-size: 16px; /* Prevent iOS zoom */
      padding: 12px;
      min-height: 44px;
    }
  }

  /* Extra small mobile devices (less than 480px) */
  @media (max-width: 480px) {
    .profile-picture-container {
      width: 80px !important;
      height: 80px !important;
      margin-top: -40px !important;
    }

    .profile-header .banner-image {
      height: 120px;
    }

    .profile-details {
      .profile-name {
        font-size: 16px;
      }

      .profile-username {
        font-size: 13px;
      }

      .profile-bio {
        font-size: 13px;
      }

      .profile-meta {
        font-size: 12px;
        gap: 8px;
      }

      .profile-stats {
        gap: 12px;
        font-size: 13px;
      }
    }

    .media-grid {
      grid-template-columns: repeat(2, 1fr);
    }
  } /* Profile action buttons styles */
  .profile-action-buttons {
    display: flex;
    gap: 10px;
    align-items: center;
  }

  .more-actions {
    display: flex;
    gap: 8px;
  }

  .action-button {
    width: 36px;
    height: 36px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    background-color: transparent;
    border: 1px solid var(--border-color, #eee);
    cursor: pointer;
    transition: background-color 0.2s;

    &:hover {
      background-color: var(--color-background-secondary, #f5f5f5);
    }
  }

  .block-button:hover {
    background-color: rgba(224, 36, 94, 0.1);
    border-color: rgba(224, 36, 94, 0.3);
  }

  .report-button:hover {
    background-color: rgba(224, 36, 94, 0.1);
    border-color: rgba(224, 36, 94, 0.3);
  }

  /* Modal styles */
  .modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    background-color: rgba(0, 0, 0, 0.5);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
  }

  .modal-container {
    background-color: var(--color-background, #ffffff);
    width: 100%;
    max-width: 450px;
    border-radius: 16px;
    overflow: hidden;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  }

  .modal-header {
    padding: 16px;
    border-bottom: 1px solid var(--border-color, #eee);
    display: flex;
    justify-content: space-between;
    align-items: center;

    h2 {
      margin: 0;
      font-size: 18px;
      font-weight: 700;
    }

    .close-button {
      background: none;
      border: none;
      font-size: 24px;
      cursor: pointer;
      padding: 0;
      color: var(--color-text-secondary, #657786);
    }
  }

  .modal-body {
    padding: 16px;

    p {
      margin-bottom: 16px;
      color: var(--color-text-primary, #14171a);
    }

    .modal-note {
      font-size: 14px;
      color: var(--color-text-secondary, #657786);
      margin-top: 8px;
    }
  }

  .report-reason-input {
    width: 100%;
    padding: 10px;
    border: 1px solid var(--border-color, #eee);
    border-radius: 4px;
    resize: vertical;
    font-family: inherit;
    margin-bottom: 8px;

    &:focus {
      border-color: var(--color-primary, #1da1f2);
      outline: none;
    }
  }

  .modal-footer {
    padding: 16px;
    border-top: 1px solid var(--border-color, #eee);
    display: flex;
    justify-content: flex-end;
    gap: 12px;

    button {
      padding: 8px 16px;
      border-radius: 20px;
      font-weight: 600;
      font-size: 14px;
      cursor: pointer;
    }

    .cancel-button {
      background-color: transparent;
      border: 1px solid var(--border-color, #eee);
      color: var(--color-text-primary, #14171a);

      &:hover {
        background-color: var(--color-background-secondary, #f5f5f5);
      }
    }

    .block-confirm-button,
    .report-confirm-button {
      background-color: var(--color-danger, #e0245e);
      color: white;
      border: none;

      &:hover {
        background-color: #c01f4e;
      }
    }
  }

  @media (max-width: 768px) {
    .modal-container {
      width: 95%;
    }
  }
</style>

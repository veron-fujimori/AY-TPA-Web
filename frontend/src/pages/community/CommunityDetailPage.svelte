<script lang="ts">
  import { navigate } from "svelte-routing";
  import { onMount } from "svelte";
  import {
    getCommunityDetails,
    requestToJoinCommunity,
    getCommunityMembers,
    getCommunityThreads,
    getCommunityTopMembers,
    getCommunityMedia,
    getJoinRequests,
    handleJoinRequest,
    manageCommunityMember,
  } from "../../services/communityApi";
  import type {
    CommunityDetailResponse,
    CommunityTab,
    MemberModalTab,
    PaginationOption,
  } from "../../types/community";
  import type { ThreadData } from "../../lib/types/thread";
  import LoadingSpinner from "../../components/common/LoadingSpinner.svelte";
  import Thread from "../../components/home/main-side/Thread.svelte";
  import CommunityMembersModal from "../../components/community/CommunityMembersModal.svelte";
  import { authStore } from "../../stores/authStore";
  import { notificationStore } from "../../stores/notificationStore";
  import LeftSidebar from "../../components/home/left-side/LeftSidebar.svelte";
  import RightSidebar from "../../components/home/right-side/RightSidebar.svelte";

  // Hamburger menu functionality
  function toggleRightSidebar(event?: MouseEvent) {
    if (event) {
      event.preventDefault();
      event.stopPropagation();
    }
    isRightSidebarOpen = !isRightSidebarOpen;
  }

  function closeRightSidebar(event?: MouseEvent) {
    if (event) {
      event.preventDefault();
      event.stopPropagation();
    }
    isRightSidebarOpen = false;
  }
  // Get route parameters
  const { params = {} } = $props();
  const communityId = $state(params.communityId || "");
  let community: CommunityDetailResponse | null = $state(null);
  let loading = $state(true);
  let error = $state("");
  let joiningCommunity = $state(false);
  let activeTab: CommunityTab = $state("top");
  // Responsive states
  let isRightSidebarOpen = $state(false);
  const isTablet = false;
  // Tab content states
  let threads: ThreadData[] = $state([]);
  let topMembers: unknown[] = $state([]);
  let mediaItems: unknown[] = $state([]);
  let threadLoading = $state(false);
  let mediaLoading = $state(false);
  let mediaPage = $state(1);
  let hasMoreMedia = $state(true);
  let threadPage = $state(1);
  let hasMoreThreads = $state(true);
  // Infinite scroll references
  let scrollTrigger = $state<HTMLElement>();
  let mediaObserver: IntersectionObserver;
  // Member modal states
  let showMemberModal = $state(false);
  let memberModalTab: MemberModalTab = $state("members");
  let members: unknown[] = $state([]);
  let moderators: unknown[] = $state([]);
  let memberSearch = $state("");
  let memberPage = $state(1);
  let memberLimit: PaginationOption = $state(25);
  let memberLoading = $state(false);
  let memberTotalPages = $state(1);
  // Track total counts for tab display
  let totalMembersCount = $state(0);
  let totalModeratorsCount = $state(0);
  // Join requests (for moderators)
  let joinRequests: unknown[] = $state([]);
  let requestsLoading = $state(false);
  let requestsPage = $state(1);
  let hasMoreRequests = $state(true);

  // Join state management - initialize based on community data from backend
  let joinState: "join" | "pending" | "joined" = $state("join");
  // Use reactive statement to update joinState based on community data
  $effect(() => {
    console.log("🔄 [DEBUG] Community data:", {
      id: community?.id,
      name: community?.name,
      is_joined: community?.is_joined,
      join_status: community?.join_status,
    });

    if (community?.is_joined) {
      joinState = "joined";
    } else if (community?.join_status === "pending") {
      joinState = "pending";
    } else {
      joinState = "join";
    }
  });
  async function loadCommunityDetails() {
    try {
      loading = true;
      error = "";

      const response = await getCommunityDetails(communityId);

      community = response.data;

      // Debug information for about tab data

      console.log(
        "📅 Creation date:",
        community?.created_at,
        "Formatted:",
        formatDate(community?.created_at)
      );

      console.log("🔍 [DEBUG] Community join status fields:", {
        is_joined: community?.is_joined,
        join_status: community?.join_status,
        typeof_is_joined: typeof community?.is_joined,
        typeof_join_status: typeof community?.join_status,
      });

      // Load initial content for the current active tab
      if (community) {
        console.log(
          "🔄 Loading tab content for:",
          community.name,
          "active tab:",
          activeTab
        );
        await loadTabContent(activeTab);
      }
    } catch (err) {
      error =
        err instanceof Error ? err.message : "Failed to load community details";
    } finally {
      loading = false;
    }
  }

  async function loadTabContent(tab: CommunityTab) {
    if (!community) return;

    try {
      switch (tab) {
        case "top":
          await Promise.all([loadTopMembers(), loadThreads("top")]);
          break;
        case "latest":
          await loadThreads("latest");
          break;
        case "media":
          await loadMedia();
          break;
        case "about":
          // About content is already loaded with community details
          break;
        case "manage-members":
          if (community.canManageMembers) {
            await loadJoinRequests();
          }
          break;
      }
    } catch (err) {}
  }
  async function loadTopMembers() {
    try {
      const response = await getCommunityTopMembers(communityId);

      topMembers = response.data.members;
    } catch (err) {}
  }

  // Function to refresh only top members data without full page reload
  async function refreshTopMembers() {
    if (activeTab === "top") {
      await loadTopMembers();
    }
  }
  async function loadThreads(sortBy: "top" | "latest") {
    try {
      threadLoading = true;
      console.log(
        `🧵 Loading ${sortBy} threads for community:`,
        communityId,
        "page:",
        threadPage
      );
      const response = await getCommunityThreads(
        communityId,
        threadPage,
        10,
        sortBy
      );

      if (threadPage === 1) {
        threads = response.data.threads;
      } else {
        threads = [...threads, ...response.data.threads];
      }
      hasMoreThreads = response.data.hasMore;
      console.log(
        `📝 ${sortBy} threads data:`,
        threads,
        "hasMore:",
        hasMoreThreads
      );
    } catch (err) {
    } finally {
      threadLoading = false;
    }
  }
  async function loadMedia(append = false) {
    try {
      mediaLoading = true;
      console.log(
        "🎬 Loading media for community:",
        communityId,
        "page:",
        mediaPage,
        "append:",
        append
      );
      const response = await getCommunityMedia(communityId, mediaPage, 15);

      if (append) {
        mediaItems = [...mediaItems, ...response.data.media];
      } else {
        mediaItems = response.data.media;
      }
      hasMoreMedia = response.data.hasMore;
    } catch (err) {
    } finally {
      mediaLoading = false;
    }
  }

  // Infinite scroll for media
  function setupMediaInfiniteScroll() {
    if (mediaObserver) {
      mediaObserver.disconnect();
    }

    mediaObserver = new IntersectionObserver(
      (entries) => {
        const target = entries[0];
        if (
          target.isIntersecting &&
          hasMoreMedia &&
          !mediaLoading &&
          activeTab === "media"
        ) {
          console.log(
            "🔄 Triggering infinite scroll for media - loading page:",
            mediaPage + 1
          );
          mediaPage++;
          loadMedia(true);
        }
      },
      {
        root: null,
        rootMargin: "100px",
        threshold: 0.1,
      }
    );

    if (scrollTrigger) {
      mediaObserver.observe(scrollTrigger);
    }
  }
  // Setup infinite scroll when scrollTrigger is ready and tab is media
  $effect(() => {
    if (scrollTrigger && activeTab === "media") {
      setupMediaInfiniteScroll();
    } else if (mediaObserver) {
      // Clean up observer when not on media tab
      mediaObserver.disconnect();
    }
  });

  // Cleanup observer on component destroy
  $effect(() => {
    return () => {
      if (mediaObserver) {
        mediaObserver.disconnect();
      }
    };
  });
  async function loadJoinRequests() {
    try {
      requestsLoading = true;
      console.log(
        "📋 Loading join requests for community:",
        communityId,
        "page:",
        requestsPage
      );
      const response = await getJoinRequests(communityId, requestsPage, 10);

      if (requestsPage === 1) {
        joinRequests = response.data.requests;
      } else {
        joinRequests = [...joinRequests, ...response.data.requests];
      }
      hasMoreRequests = response.data.hasMore;
      console.log(
        "🔔 Join requests data:",
        joinRequests,
        "hasMore:",
        hasMoreRequests
      );
    } catch (err) {
      // Reset the requests array on error for the first page
      if (requestsPage === 1) {
        joinRequests = [];
      }
      error = "Failed to load join requests";
    } finally {
      requestsLoading = false;
    }
  }
  async function loadMembers(modalTab: MemberModalTab) {
    try {
      memberLoading = true;
      console.log(
        "👤 Loading members for community:",
        communityId,
        "tab:",
        modalTab,
        "page:",
        memberPage,
        "search:",
        memberSearch
      );

      // Use role-based filtering from the backend for better performance
      const roleFilter = modalTab === "members" ? "member" : "all";
      const response = await getCommunityMembers(
        communityId,
        memberPage,
        memberLimit,
        roleFilter,
        memberSearch || undefined
      );

      if (modalTab === "members") {
        // When searching, use the data as-is from backend (already filtered)
        // When not searching, apply role filtering for safety
        const regularMembers = memberSearch
          ? response.data.members || []
          : (response.data.members || []).filter(
              (member) => member.role === "member"
            );
        if (memberPage === 1) {
          members = regularMembers;
        } else {
          // For pagination, replace instead of append
          members = regularMembers;
        }
      } else {
        // For moderators tab
        if (memberSearch) {
          // When searching, use the data as-is from backend (already filtered)
          const searchResults = [
            ...(response.data.moderators || []),
            ...(response.data.members || []),
          ];

          // Remove duplicates by user ID
          const uniqueResults = searchResults.filter(
            (mod, index, arr) =>
              arr.findIndex((m) => m.user_id === mod.user_id) === index
          );
          if (memberPage === 1) {
            moderators = uniqueResults;
          } else {
            // For pagination, replace instead of append
            moderators = uniqueResults;
          }
        } else {
          // When not searching, combine moderators and creators (role='moderator' or 'creator')
          const allModerators = [
            ...(response.data.moderators || []).filter(
              (mod) => mod.role === "moderator" || mod.role === "creator"
            ),
            ...(response.data.members || []).filter(
              (member) =>
                member.role === "moderator" || member.role === "creator"
            ),
          ];

          // Remove duplicates by user ID
          const uniqueModerators = allModerators.filter(
            (mod, index, arr) =>
              arr.findIndex((m) => m.user_id === mod.user_id) === index
          );
          if (memberPage === 1) {
            moderators = uniqueModerators;
          } else {
            // For pagination, replace instead of append
            moderators = uniqueModerators;
          }
        }
      }

      // Calculate total pages correctly based on active tab content
      // For moderators tab, calculate based on actual moderators shown
      // For members tab, use API total (which includes all regular members)
      let totalItems = 0;
      if (modalTab === "moderators") {
        // For moderators tab, use actual count of moderators we have
        totalItems = moderators.length;
      } else {
        // For members tab, use API total count
        totalItems = response.data.total || 0;
      }

      memberTotalPages =
        totalItems > 0 ? Math.max(1, Math.ceil(totalItems / memberLimit)) : 1;

      // Log for debugging
      console.log(
        `📊 Pagination: tab=${modalTab}, items=${totalItems}, limit=${memberLimit}, pages=${memberTotalPages}`
      );
    } catch (err) {
      // Reset arrays on error and show empty state
      if (modalTab === "members") {
        members = [];
      } else {
        moderators = [];
      }
    } finally {
      memberLoading = false;
    }
  }

  function formatMemberCount(count: number): string {
    if (count >= 1000000) {
      return `${(count / 1000000).toFixed(1)}M`;
    } else if (count >= 1000) {
      return `${(count / 1000).toFixed(1)}K`;
    }
    return count.toString();
  }
  function formatDate(dateString: string): string {
    if (!dateString) return "Date not available";
    try {
      const date = new Date(dateString);
      if (isNaN(date.getTime())) {
        return "Invalid date";
      }
      return date.toLocaleDateString("en-US", {
        month: "long",
        day: "numeric",
        year: "numeric",
      });
    } catch (error) {
      return "Error formatting date";
    }
  }

  function goBack() {
    navigate("/community");
  }
  async function handleJoinCommunity() {
    if (!community || joiningCommunity || joinState !== "join") return;

    console.log("🚀 [DEBUG] Current states:", {
      community: !!community,
      joiningCommunity,
      joinState,
      community_id: community?.id,
    });

    try {
      joiningCommunity = true;
      console.log(
        "📡 [DEBUG] Sending join request for community:",
        community.id
      );
      await requestToJoinCommunity({ community_id: community.id });

      console.log(
        "✅ [DEBUG] Join request successful, updating community state"
      );
      // Update the community status to show it's pending
      community.join_status = "pending";
      community.is_joined = false; // Make sure this is consistent

      console.log("🔄 [DEBUG] Updated community data:", {
        is_joined: community.is_joined,
        join_status: community.join_status,
      });

      // joinState will be updated automatically by the $effect
    } catch (err) {
      const errorMessage =
        err instanceof Error ? err.message : "Failed to send join request";
      alert(`Error: ${errorMessage}`);
    } finally {
      joiningCommunity = false;
      console.log(
        "🏁 [DEBUG] handleJoinCommunity finished, joiningCommunity:",
        false
      );
    }
  }
  async function handleTabChange(tab: CommunityTab) {
    if (activeTab === tab) return;

    activeTab = tab;

    // Reset pagination for new tab
    threadPage = 1;
    mediaPage = 1;
    requestsPage = 1;

    await loadTabContent(tab);
  }
  async function openMemberModal() {
    showMemberModal = true;
    memberModalTab = "members";
    memberPage = 1;
    memberSearch = "";
    memberLimit = 25;

    // Load initial counts for both tabs and data for the active tab
    await loadInitialMemberCounts();
    await loadMembers("members");
  }
  async function loadInitialMemberCounts() {
    try {
      memberLoading = true;
      // Load data for all roles to get the counts
      const response = await getCommunityMembers(
        communityId,
        1,
        25,
        "all",
        undefined
      );

      // Count regular members (role='member')
      totalMembersCount = (response.data.members || []).filter(
        (member) => member.role === "member"
      ).length;

      // For moderators, count only the moderators and creators from the response
      const allModerators = [
        ...(response.data.moderators || []).filter(
          (mod) => mod.role === "moderator" || mod.role === "creator"
        ),
        ...(response.data.members || []).filter(
          (member) => member.role === "moderator" || member.role === "creator"
        ),
      ];

      // Remove duplicates by user ID
      const uniqueModerators = allModerators.filter(
        (mod, index, arr) =>
          arr.findIndex((m) => m.user_id === mod.user_id) === index
      );
      totalModeratorsCount = uniqueModerators.length;

      // If the API response has total counts, use those instead
      if (response.data.total !== undefined) {
        // This is a rough estimation since the API doesn't separate counts by role
        // We'll use the loaded data as a sample to estimate
        console.log(
          "Using API total count:",
          response.data.total,
          "for estimation"
        );
      }
    } catch (err) {
      totalMembersCount = 0;
      totalModeratorsCount = 0;
    } finally {
      memberLoading = false;
    }
  }
  function closeMemberModal() {
    showMemberModal = false;
    members = [];
    moderators = [];
    memberSearch = "";
    memberPage = 1;
    totalMembersCount = 0;
    totalModeratorsCount = 0;
  }

  async function handleMemberModalTabChange(
    event: CustomEvent<MemberModalTab>
  ) {
    const tab = event.detail;
    memberModalTab = tab;
    memberPage = 1;
    memberSearch = "";
    await loadMembers(tab);
  }
  async function handleMemberSearch(event: CustomEvent<string>) {
    // With the client-side search implementation in the modal,
    // we don't need to do anything here anymore
    // The search is handled entirely within the modal component
  }
  async function handleMemberLimitChange(event: CustomEvent<PaginationOption>) {
    memberLimit = event.detail;
    memberPage = 1;
    await loadMembers(memberModalTab);
  }

  async function handleMemberPageChange(event: CustomEvent<number>) {
    memberPage = event.detail;
    await loadMembers(memberModalTab);
  }

  async function loadMoreContent() {
    if (activeTab === "latest" || activeTab === "top") {
      if (!threadLoading && hasMoreThreads) {
        threadPage += 1;
        await loadThreads(activeTab === "top" ? "top" : "latest");
      }
    } else if (activeTab === "media") {
      if (!mediaLoading && hasMoreMedia) {
        mediaPage += 1;
        await loadMedia(true);
      }
    } else if (activeTab === "manage-members") {
      if (!requestsLoading && hasMoreRequests) {
        requestsPage += 1;
        await loadJoinRequests();
      }
    }
  }
  async function handleJoinRequestAction(
    requestId: string,
    action: "approve" | "reject"
  ) {
    try {
      await handleJoinRequest(communityId, { requestId, action });

      // Remove the processed request from the list
      joinRequests = joinRequests.filter((req) => req.id !== requestId);

      // Update member count in the UI when approving a request
      if (action === "approve" && community) {
        // Increment the member count
        community.member_count += 1;

        // Also update the total members count for the modal
        totalMembersCount += 1;
      }

      // Show success message
      notificationStore.success(`Request ${action}d successfully!`);
    } catch (err) {
      notificationStore.error(`Failed to ${action} request`);
    }
  }
  async function handleMemberAction(
    memberId: string,
    action: "promote" | "demote" | "remove"
  ) {
    try {
      await manageCommunityMember(communityId, { userId: memberId, action });

      // Update counts based on action
      if (action === "promote") {
        totalMembersCount = Math.max(0, totalMembersCount - 1);
        totalModeratorsCount += 1;
      } else if (action === "demote") {
        totalMembersCount += 1;
        totalModeratorsCount = Math.max(0, totalModeratorsCount - 1);
      } else if (action === "remove") {
        if (memberModalTab === "members") {
          totalMembersCount = Math.max(0, totalMembersCount - 1);
        } else {
          totalModeratorsCount = Math.max(0, totalModeratorsCount - 1);
        }
      }

      // Refresh member list and reload counts to ensure accuracy
      memberPage = 1;
      await loadMembers(memberModalTab);

      // Reload accurate counts from server after a short delay
      setTimeout(async () => {
        await loadInitialMemberCounts();
      }, 500);

      notificationStore.success(`Member ${action}d successfully!`);
    } catch (err) {
      notificationStore.error(`Failed to ${action} member`);
    }
  }
  function navigateToProfile(username: string) {
    // Store current page info before navigating
    sessionStorage.setItem("returnToCommunity", communityId);
    navigate(`/profile/${username}`);
  }

  function navigateToThread(threadId: string) {
    navigate(`/thread/${threadId}`);
  }
  onMount(() => {
    if (communityId) {
      loadCommunityDetails();
    }

    // Check if user returned from a profile page
    const returnToCommunity = sessionStorage.getItem("returnToCommunity");
    if (returnToCommunity === communityId) {
      console.log(
        "🔄 Returned from profile page, refreshing community data..."
      );
      sessionStorage.removeItem("returnToCommunity");
      // Small delay to ensure any follow actions have been processed
      setTimeout(() => {
        loadCommunityDetails();
      }, 500);
    }

    // Listen for page visibility changes to refresh data when user returns
    const handleVisibilityChange = () => {
      if (!document.hidden && communityId) {
        loadCommunityDetails();
      }
    };

    // Listen for window focus to refresh data when user returns from other tabs/windows
    const handleWindowFocus = () => {
      if (communityId) {
        loadCommunityDetails();
      }
    };

    // Listen for custom events that might indicate data should be refreshed
    const handleDataRefresh = () => {
      if (communityId) {
        console.log(
          "🔄 Data refresh event received, refreshing community data..."
        );
        loadCommunityDetails();
      }
    }; // Listen for specific user follow/unfollow events
    const handleUserFollowUpdate = (event: Event) => {
      const customEvent = event as CustomEvent;
      if (communityId) {
        const { username, action, newFollowerCount } = customEvent.detail;
        console.log(
          `🔄 User follow update detected: ${username} ${action}ed (new count: ${newFollowerCount})`
        );

        // Update local top members data immediately if user is in the list
        if (topMembers && topMembers.length > 0) {
          const memberIndex = topMembers.findIndex(
            (member) => member.username === username
          );
          if (memberIndex !== -1) {
            console.log(
              `📊 Updating ${username} follower count from ${topMembers[memberIndex].followerCount} to ${newFollowerCount}`
            );
            topMembers = topMembers.map((member) => {
              if (member.username === username) {
                return { ...member, followerCount: newFollowerCount };
              }
              return member;
            });
          }
        }

        // Do a lightweight refresh of top members data to get any new rankings
        if (activeTab === "top") {
          setTimeout(() => {
            refreshTopMembers();
          }, 200);
        }
      }
    };

    // Listen for popstate events (browser back/forward)
    const handlePopState = () => {
      if (communityId) {
        console.log(
          "🔄 Browser navigation detected, refreshing community data..."
        );
        loadCommunityDetails();
      }
    };

    // Listen for beforeunload to clear any stored navigation state
    const handleBeforeUnload = () => {
      sessionStorage.removeItem("returnToCommunity");
    };

    document.addEventListener("visibilitychange", handleVisibilityChange);
    window.addEventListener("focus", handleWindowFocus);
    window.addEventListener("communityDataRefresh", handleDataRefresh);
    window.addEventListener("userFollowUpdated", handleUserFollowUpdate);
    window.addEventListener("popstate", handlePopState);
    window.addEventListener("beforeunload", handleBeforeUnload);

    // Cleanup
    return () => {
      document.removeEventListener("visibilitychange", handleVisibilityChange);
      window.removeEventListener("focus", handleWindowFocus);
      window.removeEventListener("communityDataRefresh", handleDataRefresh);
      window.removeEventListener("userFollowUpdated", handleUserFollowUpdate);
      window.removeEventListener("popstate", handlePopState);
      window.removeEventListener("beforeunload", handleBeforeUnload);
    };
  });
</script>

<svelte:head>
  <title>{community ? community.name : "Community"} - AY Forum</title>
</svelte:head>

<!-- <svelte:window bind:innerWidth /> -->

<div class="authenticated-layout-container">
  <aside class="left-sidebar-wrapper">
    <LeftSidebar />
  </aside>
  <main class="main-content-area">
    <!-- Hamburger menu button for tablet -->
    {#if isTablet}
      <button
        type="button"
        class="hamburger-menu-btn"
        class:close-mode={isRightSidebarOpen}
        onclick={toggleRightSidebar}
        aria-label={isRightSidebarOpen ? "Close menu" : "Open menu"}
      >
        <div class="hamburger-lines">
          <span></span>
          <span></span>
          <span></span>
        </div>
      </button>
    {/if}

    <div class="community-detail-page">
      <!-- Header with back button -->
      <header class="page-header">
        <button type="button" class="back-btn" onclick={goBack}>
          <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
            <path
              d="M20 11H7.83l5.59-5.59L12 4l-8 8 8 8 1.42-1.41L7.83 13H20v-2z"
            />
          </svg>
          Back to Communities
        </button>
      </header>

      {#if loading}
        <div class="loading-container">
          <LoadingSpinner />
        </div>
      {:else if error}
        <div class="error-container">
          <h2>Error Loading Community</h2>
          <p>{error}</p>
          <button type="button" class="retry-btn" onclick={loadCommunityDetails}
            >Try Again</button
          >
        </div>
      {:else if community}
        <div class="community-detail">
          <!-- Community Banner -->
          <div class="banner-section">
            {#if community.banner}
              <div
                class="banner"
                style="background-image: url({community.banner})"
              >
                <div class="banner-overlay"></div>
              </div>
            {:else}
              <div class="banner-placeholder"></div>
            {/if}

            <!-- Community Avatar and Info -->
            <div class="community-header">
              <div class="avatar-container">
                {#if community.icon}
                  <img
                    src={community.icon}
                    alt={community.name}
                    class="community-avatar"
                  />
                {:else}
                  <div class="avatar-placeholder">
                    {community.name.charAt(0).toUpperCase()}
                  </div>
                {/if}
              </div>
              <div class="community-info">
                <h1 class="community-name">{community.name}</h1>
                <button
                  type="button"
                  class="member-count-btn"
                  onclick={openMemberModal}
                >
                  {formatMemberCount(community.member_count)} members
                </button>
                <p class="created-date">
                  Created on {formatDate(community.created_at)}
                </p>
              </div>

              <!-- Join Button -->
              <div class="action-buttons">
                {#if joinState === "join"}
                  <button
                    type="button"
                    class="join-btn"
                    class:loading={joiningCommunity}
                    onclick={handleJoinCommunity}
                    disabled={joiningCommunity}
                  >
                    {#if joiningCommunity}
                      <svg
                        class="spinner"
                        width="16"
                        height="16"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                      >
                        <path
                          d="M12 2v4m0 12v4M4.93 4.93l2.83 2.83m8.48 8.48l2.83 2.83M2 12h4m12 0h4M4.93 19.07l2.83-2.83m8.48-8.48l2.83-2.83"
                        />
                      </svg>
                      Joining...
                    {:else}
                      <svg
                        width="16"
                        height="16"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="2"
                      >
                        <path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2" />
                        <circle cx="9" cy="7" r="4" />
                        <line x1="19" y1="8" x2="19" y2="14" />
                        <line x1="22" y1="11" x2="16" y2="11" />
                      </svg>
                      Request to Join
                    {/if}
                  </button>
                {:else if joinState === "pending"}
                  <div class="pending-status">
                    <svg
                      width="16"
                      height="16"
                      viewBox="0 0 24 24"
                      fill="currentColor"
                    >
                      <path
                        d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-2 15l-5-5 1.41-1.41L10 14.17l7.59-7.59L19 8l-9 9z"
                      />
                    </svg>
                    Pending
                  </div>
                {:else if joinState === "joined"}
                  <div class="joined-status">
                    <svg
                      width="16"
                      height="16"
                      viewBox="0 0 24 24"
                      fill="currentColor"
                    >
                      <path d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
                    </svg>
                    Joined
                  </div>
                {/if}
              </div>
            </div>
          </div>

          <!-- Tabs Navigation -->
          <div class="tabs-section">
            <nav class="tabs-nav">
              <button
                type="button"
                class="tab-btn"
                class:active={activeTab === "top"}
                onclick={() => handleTabChange("top")}
              >
                Top
              </button>
              <button
                type="button"
                class="tab-btn"
                class:active={activeTab === "latest"}
                onclick={() => handleTabChange("latest")}
              >
                Latest
              </button>
              <button
                type="button"
                class="tab-btn"
                class:active={activeTab === "media"}
                onclick={() => handleTabChange("media")}
              >
                Media
              </button>
              <button
                type="button"
                class="tab-btn"
                class:active={activeTab === "about"}
                onclick={() => handleTabChange("about")}
              >
                About
              </button>
              {#if community.canManageMembers}
                <button
                  type="button"
                  class="tab-btn"
                  class:active={activeTab === "manage-members"}
                  onclick={() => handleTabChange("manage-members")}
                >
                  Manage Members
                </button>
              {/if}
            </nav>
          </div>

          <!-- Tab Content -->
          <div class="content-section">
            {#if activeTab === "top"}
              <div class="top-content">
                <!-- Top Members Section -->
                {#if topMembers.length > 0}
                  <section class="top-members-section">
                    <div class="section-header">
                      <h3>Top Members</h3>
                      <p class="section-subtitle">
                        Top 3 members by follower count
                      </p>
                    </div>
                    <div class="top-members-grid">
                      {#each topMembers.slice(0, 3) as member, index}
                        <div
                          class="top-member-card"
                          onclick={() => navigateToProfile(member.username)}
                        >
                          <div class="member-rank">#{index + 1}</div>
                          <img
                            src={member.profilePicture || "/default-avatar.png"}
                            alt={member.name}
                            class="member-avatar"
                          />
                          <div class="member-info">
                            <div class="member-name-section">
                              <h4>{member.name}</h4>
                              {#if member.isVerified}
                                <svg
                                  class="verified-icon"
                                  width="16"
                                  height="16"
                                  viewBox="0 0 24 24"
                                  fill="currentColor"
                                >
                                  <path
                                    d="M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01L12 2z"
                                  />
                                </svg>
                              {/if}
                            </div>
                            <p>@{member.username}</p>
                            <span class="member-stats">
                              {formatMemberCount(member.followerCount)} followers
                            </span>
                          </div>
                        </div>
                      {/each}
                    </div>
                  </section>
                {/if}<!-- Top Threads Section -->
                <section class="threads-section">
                  <div class="section-header">
                    <h3>Most Engaging Threads</h3>
                    <p class="section-subtitle">
                      Sorted by likes in descending order
                    </p>
                  </div>
                  {#if threadLoading && threads.length === 0}
                    <div class="loading-threads">
                      <LoadingSpinner />
                    </div>
                  {:else if threads.length > 0}
                    <div class="threads-list">
                      {#each threads as thread}
                        <button
                          type="button"
                          onclick={() => navigateToThread(thread.id)}
                          class="thread-wrapper"
                        >
                          <Thread {thread} />
                        </button>
                      {/each}
                    </div>
                    {#if hasMoreThreads}
                      <button
                        type="button"
                        class="load-more-btn"
                        onclick={loadMoreContent}
                        disabled={threadLoading}
                      >
                        {threadLoading ? "Loading..." : "Load More"}
                      </button>
                    {/if}
                  {:else}
                    <div class="empty-content">
                      <p>No threads found in this community.</p>
                    </div>
                  {/if}
                </section>
              </div>
            {:else if activeTab === "latest"}
              <div class="latest-content">
                <section class="threads-section">
                  <div class="section-header">
                    <h3>Latest Threads</h3>
                    <p class="section-subtitle">
                      Sorted by creation time, newest first
                    </p>
                  </div>
                  {#if threadLoading && threads.length === 0}
                    <div class="loading-threads">
                      <LoadingSpinner />
                    </div>
                  {:else if threads.length > 0}
                    <div class="threads-list">
                      {#each threads as thread}
                        <button
                          type="button"
                          onclick={() => navigateToThread(thread.id)}
                          class="thread-wrapper"
                        >
                          <Thread {thread} />
                        </button>
                      {/each}
                    </div>
                    {#if hasMoreThreads}
                      <button
                        type="button"
                        class="load-more-btn"
                        onclick={loadMoreContent}
                        disabled={threadLoading}
                      >
                        {threadLoading ? "Loading..." : "Load More"}
                      </button>
                    {/if}
                  {:else}
                    <div class="empty-content">
                      <p>No threads found in this community.</p>
                    </div>
                  {/if}
                </section>
              </div>
            {:else if activeTab === "media"}
              <div class="media-content">
                <section class="media-section">
                  <div class="section-header">
                    <h3>Community Media</h3>
                    <p class="section-subtitle">
                      Images, videos, and GIFs shared in this community
                    </p>
                  </div>
                  {#if mediaLoading && mediaItems.length === 0}
                    <div class="loading-media">
                      <LoadingSpinner />
                    </div>
                  {:else if mediaItems.length > 0}
                    <div class="media-grid">
                      {#each mediaItems as media, index}
                        <div
                          class="media-item"
                          data-media-index={index}
                          onclick={() => navigateToThread(media.threadId)}
                          onkeydown={(e) =>
                            e.key === "Enter" &&
                            navigateToThread(media.threadId)}
                          role="button"
                          tabindex="0"
                          aria-label="View thread with this media"
                        >
                          <div class="media-container">
                            {#if media.type === "video"}
                              <video
                                src={media.url}
                                poster={media.thumbnail}
                                preload="metadata"
                                muted
                              >
                                <track kind="captions" src="" label="English" />
                              </video>
                              <div class="play-icon">
                                <svg
                                  width="24"
                                  height="24"
                                  viewBox="0 0 24 24"
                                  fill="white"
                                >
                                  <path d="M8 5v14l11-7z" />
                                </svg>
                              </div>
                            {:else if media.type === "gif"}
                              <img
                                src={media.url}
                                alt="GIF content"
                                loading="lazy"
                              />
                              <div class="gif-badge">GIF</div>
                            {:else}
                              <img
                                src={media.url}
                                alt="Community media"
                                loading="lazy"
                              />
                            {/if}
                          </div>
                          <div class="media-overlay">
                            <div class="media-info">
                              {#if media.author}
                                <div class="author-info">
                                  <img
                                    src={media.author.profilePicture ||
                                      "/default-avatar.png"}
                                    alt={media.author.name}
                                    class="author-avatar"
                                  />
                                  <span class="author-name"
                                    >@{media.author.username}</span
                                  >
                                </div>
                              {/if}
                              <button
                                type="button"
                                class="view-thread-btn"
                                aria-label="View full thread"
                              >
                                <svg
                                  width="16"
                                  height="16"
                                  viewBox="0 0 24 24"
                                  fill="currentColor"
                                >
                                  <path
                                    d="M9 5v2h6.59L4 18.59 5.41 20 17 8.41V15h2V5z"
                                  />
                                </svg>
                                View Thread
                              </button>
                            </div>
                          </div>
                        </div>
                      {/each}
                    </div>

                    <!-- Infinite scroll trigger -->
                    <div
                      class="scroll-trigger"
                      bind:this={scrollTrigger}
                      style="height: 1px; margin-top: 20px;"
                    ></div>

                    {#if mediaLoading}
                      <div class="loading-more">
                        <LoadingSpinner />
                        <span>Loading more media...</span>
                      </div>
                    {/if}

                    {#if hasMoreMedia && !mediaLoading}
                      <button
                        type="button"
                        class="load-more-btn"
                        onclick={loadMoreContent}
                        aria-label="Load more media"
                      >
                        Load More Media
                      </button>
                    {/if}
                  {:else}
                    <div class="empty-content">
                      <div class="empty-icon">
                        <svg
                          width="64"
                          height="64"
                          viewBox="0 0 24 24"
                          fill="currentColor"
                        >
                          <path
                            d="M21 19V5c0-1.1-.9-2-2-2H5c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h14c1.1 0 2-.9 2-2zM8.5 13.5l2.5 3.01L14.5 12l4.5 6H5l3.5-4.5z"
                          />
                        </svg>
                      </div>
                      <h3>No Media Yet</h3>
                      <p>
                        This community hasn't shared any images, videos, or GIFs
                        yet.
                      </p>
                      <p>Be the first to share some visual content!</p>
                    </div>
                  {/if}
                </section>
              </div>
            {:else if activeTab === "about"}
              <div class="about-content">
                <!-- Creator Section -->
                {#if community?.creator}
                  <section class="creator-section">
                    <h3>Creator</h3>
                    <div
                      class="creator-card"
                      onclick={() =>
                        community &&
                        navigateToProfile(community.creator.username)}
                    >
                      <img
                        src={community.creator.profilePicture ||
                          "/default-avatar.png"}
                        alt={community.creator.name}
                        class="creator-avatar"
                      />
                      <div class="creator-info">
                        <div class="creator-name-section">
                          <h4>{community.creator.name}</h4>
                          {#if community.creator.isVerified}
                            <svg
                              class="verified-icon"
                              width="16"
                              height="16"
                              viewBox="0 0 24 24"
                              fill="currentColor"
                            >
                              <path
                                d="M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01L12 2z"
                              />
                            </svg>
                          {/if}
                        </div>
                        <p>@{community.creator.username}</p>
                      </div>
                    </div>
                  </section>
                {/if}

                <!-- Creation Date Section -->
                <section class="creation-date-section">
                  <h3>Creation Date</h3>
                  <div class="creation-date-info">
                    <span class="date-value"
                      >{community.created_at
                        ? formatDate(community.created_at)
                        : "Date not available"}</span
                    >
                  </div>
                </section>

                <!-- Rules -->
                {#if community.rules && community.rules.length > 0}
                  <section class="rules-section">
                    <h3>Community Rules</h3>
                    <ol class="rules-list">
                      {#each community.rules as rule, index}
                        <li class="rule-item">
                          <span class="rule-number">{index + 1}</span>
                          <span class="rule-text">{rule}</span>
                        </li>
                      {/each}
                    </ol>
                  </section>
                {/if}

                <!-- Moderators -->
                {#if community.moderators && community.moderators.length > 0}
                  <section class="moderators-section">
                    <h3>Current Moderators</h3>
                    <div class="moderators-list">
                      {#each community.moderators as moderator}
                        <div
                          class="moderator-item"
                          onclick={() =>
                            navigateToProfile(moderator.user.username)}
                        >
                          <img
                            src={moderator.user.profilePicture ||
                              "/default-avatar.png"}
                            alt={moderator.user.name}
                            class="moderator-avatar"
                          />
                          <div class="moderator-info">
                            <div class="moderator-name-section">
                              <h4>{moderator.user.name}</h4>
                              {#if moderator.user.isVerified}
                                <svg
                                  class="verified-icon"
                                  width="16"
                                  height="16"
                                  viewBox="0 0 24 24"
                                  fill="currentColor"
                                >
                                  <path
                                    d="M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01L12 2z"
                                  />
                                </svg>
                              {/if}
                            </div>
                            <p>@{moderator.user.username}</p>
                            <span class="moderator-role">{moderator.role}</span>
                          </div>
                        </div>
                      {/each}
                    </div>
                  </section>
                {/if}
              </div>
            {:else if activeTab === "manage-members" && community.canManageMembers}
              <div class="manage-content">
                <section class="join-requests-section">
                  <h3>Join Requests</h3>
                  {#if requestsLoading && joinRequests.length === 0}
                    <div class="loading-requests">
                      <LoadingSpinner />
                    </div>
                  {:else if joinRequests.length > 0}
                    <div class="requests-list">
                      {#each joinRequests as request}
                        <div class="request-item">
                          <div class="request-user">
                            <img
                              src={request.user.profilePicture ||
                                "/default-avatar.png"}
                              alt={request.user.name}
                              class="user-avatar"
                            />
                            <div class="user-info">
                              <h4>{request.user.name}</h4>
                              <p>@{request.user.username}</p>
                            </div>
                          </div>
                          <div class="request-actions">
                            <button
                              type="button"
                              class="approve-btn"
                              onclick={() =>
                                handleJoinRequestAction(request.id, "approve")}
                            >
                              Approve
                            </button>
                            <button
                              type="button"
                              class="reject-btn"
                              onclick={() =>
                                handleJoinRequestAction(request.id, "reject")}
                            >
                              Reject
                            </button>
                          </div>
                        </div>
                      {/each}
                    </div>
                    {#if hasMoreRequests}
                      <button
                        type="button"
                        class="load-more-btn"
                        onclick={loadMoreContent}
                        disabled={requestsLoading}
                      >
                        {requestsLoading ? "Loading..." : "Load More"}
                      </button>
                    {/if}
                  {:else}
                    <div class="empty-content">
                      <p>No pending join requests.</p>
                    </div>
                  {/if}
                </section>
              </div>
            {/if}
          </div>
        </div>
      {:else}
        <div class="error-container">
          <h2>Community Not Found</h2>
          <p>
            The community you're looking for doesn't exist or has been removed.
          </p>
          <button type="button" class="retry-btn" onclick={goBack}
            >Back to Communities</button
          >
        </div>
      {/if}
    </div>
  </main>

  <!-- Right Sidebar for tablet/desktop -->
  <aside
    class="right-sidebar-wrapper"
    class:open={isRightSidebarOpen && isTablet}
  >
    <RightSidebar />
  </aside>

  <!-- Sidebar Overlay for tablet -->
  {#if isTablet}
    <div
      class="sidebar-overlay"
      class:active={isRightSidebarOpen}
      onclick={closeRightSidebar}
      role="button"
      tabindex="-1"
      onkeydown={(e) => e.key === "Escape" && closeRightSidebar()}
    ></div>
  {/if}
</div>

<!-- Member Modal -->
<CommunityMembersModal
  isOpen={showMemberModal}
  {members}
  {moderators}
  isLoading={memberLoading}
  activeTab={memberModalTab}
  searchQuery={memberSearch}
  currentLimit={memberLimit}
  currentPage={memberPage}
  totalPages={memberTotalPages}
  currentUserId={$authStore.user?.id}
  communityCreatorId={community?.creator?.id}
  {totalMembersCount}
  {totalModeratorsCount}
  on:close={closeMemberModal}
  on:tabChange={handleMemberModalTabChange}
  on:search={handleMemberSearch}
  on:limitChange={handleMemberLimitChange}
  on:pagechange={handleMemberPageChange}
  on:navigateToProfile={(e) => navigateToProfile(e.detail)}
  on:memberAction={(e) =>
    handleMemberAction(e.detail.memberId, e.detail.action)}
/>

<style>
  /* Responsive Layout Container */
  .authenticated-layout-container {
    display: grid;
    min-height: 100vh;
    background: var(--background-primary);
    transition: grid-template-columns 0.3s ease;
  }

  /* Desktop Layout */
  @media (min-width: 1024px) {
    .authenticated-layout-container {
      grid-template-columns: 275px minmax(0, 1fr) 350px;
    }
  }

  /* Tablet Layout */
  @media (min-width: 768px) and (max-width: 1023px) {
    .authenticated-layout-container {
      grid-template-columns: 70px minmax(0, 1fr);
    }
  }

  /* Mobile Layout */
  @media (max-width: 767px) {
    .authenticated-layout-container {
      grid-template-columns: minmax(0, 1fr);
    }
  }

  .left-sidebar-wrapper {
    position: relative;
    z-index: 1;
  }

  @media (max-width: 767px) {
    .left-sidebar-wrapper {
      display: none;
    }
  }

  .main-content-area {
    position: relative;
    overflow-x: hidden;
    background: var(--background-primary);
  }

  /* Hamburger Menu Button */
  .hamburger-menu-btn {
    position: fixed;
    top: 20px;
    right: 20px;
    z-index: 1010;
    background: var(--background-primary);
    border: 1px solid var(--border-color);
    border-radius: 8px;
    padding: 8px;
    cursor: pointer;
    transition: all 0.3s ease;
    box-shadow: var(--shadow-sm);
  }

  .hamburger-menu-btn:hover {
    background: var(--background-secondary);
  }

  .hamburger-lines {
    display: flex;
    flex-direction: column;
    gap: 3px;
    width: 20px;
    height: 16px;
  }

  .hamburger-lines span {
    display: block;
    height: 2px;
    width: 100%;
    background: var(--text-primary);
    transition: all 0.3s ease;
    transform-origin: center;
  }

  /* Close animation */
  .hamburger-menu-btn.close-mode .hamburger-lines span:nth-child(1) {
    transform: rotate(45deg) translateY(7px);
  }

  .hamburger-menu-btn.close-mode .hamburger-lines span:nth-child(2) {
    opacity: 0;
  }

  .hamburger-menu-btn.close-mode .hamburger-lines span:nth-child(3) {
    transform: rotate(-45deg) translateY(-7px);
  }

  /* Right Sidebar Overlay */
  .right-sidebar-wrapper {
    position: fixed;
    top: 0;
    right: 0;
    height: 100vh;
    width: 350px;
    z-index: 1000;
    transform: translateX(100%);
    transition: transform 0.3s ease;
    background: var(--background-primary);
    border-left: 1px solid var(--border-color);
    box-shadow: var(--shadow-lg);
  }

  .right-sidebar-wrapper.open {
    transform: translateX(0);
  }

  /* Sidebar Overlay */
  .sidebar-overlay {
    position: fixed;
    top: 0;
    left: 0;
    width: 100vw;
    height: 100vh;
    background: rgba(0, 0, 0, 0.5);
    z-index: 998;
    opacity: 0;
    visibility: hidden;
    transition: all 0.3s ease;
  }

  .sidebar-overlay.active {
    opacity: 1;
    visibility: visible;
  }

  @media (min-width: 1024px) {
    .hamburger-menu-btn {
      display: none;
    }

    .right-sidebar-wrapper {
      position: relative;
      transform: none;
      width: auto;
      height: auto;
      border: none;
      box-shadow: none;
    }

    .sidebar-overlay {
      display: none;
    }
  }

  .community-detail-page {
    min-height: 100vh;
    background: var(--background-primary);
  }

  .page-header {
    padding: 16px 24px;
    border-bottom: 1px solid var(--border-color);
    background: var(--background-primary);
    position: sticky;
    top: 0;
    z-index: 100;
  }

  .back-btn {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 16px;
    background: none;
    border: 1px solid var(--border-color);
    border-radius: 20px;
    color: var(--text-secondary);
    cursor: pointer;
    transition: all 0.2s;
    font-size: 14px;
  }

  .back-btn:hover {
    background: var(--background-secondary);
    color: var(--text-primary);
  }

  .loading-container,
  .error-container {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 400px;
    padding: 40px;
    text-align: center;
  }

  .error-container h2 {
    margin: 0 0 16px 0;
    color: var(--text-primary);
  }

  .error-container p {
    margin: 0 0 24px 0;
    color: var(--text-secondary);
  }

  .retry-btn {
    padding: 12px 24px;
    background: var(--accent-color);
    color: white;
    border: none;
    border-radius: 20px;
    cursor: pointer;
    font-weight: 600;
  }

  .retry-btn:hover {
    background: var(--accent-color-hover);
  }

  /* Banner Section */
  .banner-section {
    position: relative;
  }

  .banner {
    height: 200px;
    background-size: cover;
    background-position: center;
    position: relative;
  }

  .banner-overlay {
    position: absolute;
    inset: 0;
    background: linear-gradient(
      to bottom,
      rgba(0, 0, 0, 0.3),
      rgba(0, 0, 0, 0.6)
    );
  }

  .banner-placeholder {
    height: 200px;
    background: linear-gradient(
      135deg,
      var(--accent-color),
      var(--accent-color-hover)
    );
  }

  .community-header {
    display: flex;
    align-items: end;
    gap: 20px;
    padding: 0 24px;
    margin-top: -60px;
    position: relative;
    z-index: 10;
  }

  .avatar-container {
    flex-shrink: 0;
  }

  .community-avatar {
    width: 120px;
    height: 120px;
    border-radius: 20px;
    object-fit: cover;
    border: 4px solid var(--background-primary);
    box-shadow: var(--shadow-lg);
  }

  .avatar-placeholder {
    width: 120px;
    height: 120px;
    border-radius: 20px;
    background: var(--accent-color);
    color: white;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: 800;
    font-size: 48px;
    border: 4px solid var(--background-primary);
    box-shadow: var(--shadow-lg);
  }

  .community-info {
    flex: 1;
    padding-bottom: 20px;
  }

  .community-name {
    margin: 0 0 8px 0;
    font-size: 32px;
    font-weight: 800;
    color: var(--text-primary);
  }

  .member-count-btn {
    margin: 0 0 4px 0;
    font-size: 16px;
    font-weight: 600;
    color: var(--accent-color);
    background: none;
    border: none;
    cursor: pointer;
    text-decoration: underline;
    padding: 0;
  }

  .member-count-btn:hover {
    color: var(--accent-color-hover);
  }

  .created-date {
    margin: 0;
    font-size: 14px;
    color: var(--text-secondary);
  }

  /* Action Buttons */
  .action-buttons {
    display: flex;
    align-items: center;
    margin-left: auto;
    padding-bottom: 20px;
  }

  .join-btn {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 12px 24px;
    background: var(--accent-color);
    color: white;
    border: none;
    border-radius: 9999px;
    font-size: 14px;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s ease;
    white-space: nowrap;
  }

  .join-btn:hover:not(:disabled) {
    background: var(--accent-color-hover);
    transform: translateY(-1px);
  }

  .join-btn:disabled {
    opacity: 0.7;
    cursor: not-allowed;
  }

  .join-btn.loading {
    pointer-events: none;
  }

  .spinner {
    animation: spin 1s linear infinite;
  }

  @keyframes spin {
    from {
      transform: rotate(0deg);
    }
    to {
      transform: rotate(360deg);
    }
  }
  .joined-status {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 12px 24px;
    background: var(--success-color);
    color: white;
    border-radius: 9999px;
    font-size: 14px;
    font-weight: 600;
  }

  .pending-status {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 12px 24px;
    background: var(--warning-color, #f59e0b);
    color: white;
    border-radius: 9999px;
    font-size: 14px;
    font-weight: 600;
  }

  /* Tabs Section */
  .tabs-section {
    border-bottom: 1px solid var(--border-color);
    background: var(--background-primary);
    position: sticky;
    top: 73px;
    z-index: 50;
  }

  .tabs-nav {
    display: flex;
    padding: 0 24px;
    gap: 2px;
    overflow-x: auto;
  }

  .tab-btn {
    padding: 16px 20px;
    background: none;
    border: none;
    color: var(--text-secondary);
    font-size: 14px;
    font-weight: 600;
    cursor: pointer;
    border-bottom: 2px solid transparent;
    transition: all 0.2s;
    white-space: nowrap;
  }

  .tab-btn:hover {
    color: var(--text-primary);
    background: var(--background-secondary);
  }

  .tab-btn.active {
    color: var(--accent-color);
    border-bottom-color: var(--accent-color);
  }

  /* Content Section */
  .content-section {
    padding: 24px;
    max-width: 1200px;
    margin: 0 auto;
  }
  /* Top Members */
  .top-members-section {
    margin-bottom: 40px;
  }

  .section-header {
    margin-bottom: 20px;
  }

  .top-members-section h3 {
    margin: 0 0 4px 0;
    color: var(--text-primary);
    font-size: 20px;
  }

  .section-subtitle {
    margin: 0;
    color: var(--text-secondary);
    font-size: 14px;
    font-style: italic;
  }
  .top-members-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(350px, 1fr));
    gap: 20px;
    max-width: 1200px;
  }

  .top-member-card {
    display: flex;
    align-items: center;
    gap: 16px;
    padding: 20px;
    background: var(--background-secondary);
    border: 1px solid var(--border-color);
    border-radius: 16px;
    cursor: pointer;
    transition: all 0.3s ease;
    position: relative;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  }

  .top-member-card:hover {
    background: var(--background-hover);
    transform: translateY(-2px);
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
    border-color: var(--accent-color);
  }

  .member-rank {
    position: absolute;
    top: 12px;
    right: 16px;
    background: linear-gradient(135deg, var(--accent-color), #1d4ed8);
    color: white;
    font-size: 14px;
    font-weight: 700;
    padding: 6px 12px;
    border-radius: 20px;
    min-width: 32px;
    text-align: center;
    box-shadow: 0 2px 8px rgba(29, 155, 240, 0.3);
  }
  .member-avatar {
    width: 56px;
    height: 56px;
    border-radius: 50%;
    object-fit: cover;
    border: 3px solid var(--background-primary);
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  }

  .member-name-section {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .verified-icon {
    color: var(--accent-color);
    flex-shrink: 0;
  }

  .member-info h4 {
    margin: 0 0 4px 0;
    color: var(--text-primary);
    font-size: 18px;
    font-weight: 700;
    line-height: 1.2;
  }

  .member-info p {
    margin: 0 0 6px 0;
    color: var(--text-secondary);
    font-size: 15px;
    font-weight: 500;
  }

  .member-stats {
    color: var(--text-secondary);
    font-size: 13px;
    font-weight: 500;
    display: flex;
    align-items: center;
    gap: 8px;
  }
  /* Threads Section */
  .threads-section {
    margin-bottom: 40px;
  }

  .threads-section h3 {
    margin: 0 0 4px 0;
    color: var(--text-primary);
    font-size: 20px;
    font-weight: 700;
  }

  .threads-list {
    border: 1px solid var(--border-color);
    border-radius: 16px;
    overflow: hidden;
    background: var(--background-secondary);
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  }

  .loading-threads {
    display: flex;
    justify-content: center;
    padding: 40px;
  }
  .load-more-btn {
    display: block;
    width: 100%;
    padding: 16px;
    margin-top: 20px;
    background: var(--background-secondary);
    border: 1px solid var(--border-color);
    border-radius: 12px;
    color: var(--text-primary);
    font-size: 14px;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s ease;
  }

  .load-more-btn:hover:not(:disabled) {
    background: var(--background-hover);
    border-color: var(--accent-color);
    transform: translateY(-1px);
  }

  .load-more-btn:disabled {
    opacity: 0.6;
    cursor: not-allowed;
    transform: none;
  }
  /* Media Grid */
  .media-content {
    margin-bottom: 40px;
  }

  .media-grid {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 16px;
  }

  .media-item {
    position: relative;
    aspect-ratio: 1;
    border-radius: 12px;
    overflow: hidden;
    background: var(--background-secondary);
    cursor: pointer;
    transition: transform 0.2s ease;
  }

  .media-item:hover {
    transform: scale(1.02);
  }

  .media-item:focus {
    outline: 2px solid var(--accent-color);
    outline-offset: 2px;
  }

  .media-container {
    position: relative;
    width: 100%;
    height: 100%;
  }

  .media-item img,
  .media-item video {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  /* Play Icon for Videos */
  .play-icon {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    width: 48px;
    height: 48px;
    background: rgba(0, 0, 0, 0.7);
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: all 0.2s ease;
  }

  .media-item:hover .play-icon {
    background: rgba(0, 0, 0, 0.8);
    transform: translate(-50%, -50%) scale(1.1);
  }

  .play-icon svg {
    margin-left: 2px; /* Adjust for visual centering */
  }

  /* GIF Badge */
  .gif-badge {
    position: absolute;
    top: 8px;
    right: 8px;
    background: rgba(0, 0, 0, 0.8);
    color: white;
    padding: 4px 8px;
    border-radius: 4px;
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.5px;
  }

  /* Media Overlay with Author Info */
  .media-overlay {
    position: absolute;
    inset: 0;
    background: linear-gradient(
      to top,
      rgba(0, 0, 0, 0.8) 0%,
      rgba(0, 0, 0, 0.4) 40%,
      transparent 70%
    );
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    padding: 16px;
    opacity: 0;
    transition: opacity 0.2s ease;
  }

  .media-item:hover .media-overlay {
    opacity: 1;
  }

  .media-info {
    display: flex;
    flex-direction: column;
    gap: 8px;
    flex: 1;
  }

  .author-info {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .author-avatar {
    width: 24px;
    height: 24px;
    border-radius: 50%;
    object-fit: cover;
    border: 1px solid rgba(255, 255, 255, 0.3);
  }

  .author-name {
    color: white;
    font-size: 12px;
    font-weight: 600;
    text-shadow: 0 1px 2px rgba(0, 0, 0, 0.5);
  }

  .view-thread-btn {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 8px 12px;
    background: rgba(255, 255, 255, 0.95);
    color: var(--text-primary);
    border: none;
    border-radius: 8px;
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s ease;
    backdrop-filter: blur(8px);
    flex-shrink: 0;
  }

  .view-thread-btn:hover {
    background: white;
    transform: translateY(-1px);
  }

  .view-thread-btn svg {
    opacity: 0.7;
  }

  /* Loading and Empty States */
  .loading-media,
  .loading-more {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 12px;
    padding: 40px;
    color: var(--text-secondary);
  }

  .loading-more {
    padding: 20px;
  }

  .loading-more span {
    font-size: 14px;
    font-weight: 500;
  }

  .empty-content {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 60px 20px;
    text-align: center;
    color: var(--text-secondary);
  }

  .empty-icon {
    margin-bottom: 20px;
    opacity: 0.5;
  }

  .empty-content h3 {
    margin: 0 0 12px 0;
    font-size: 20px;
    font-weight: 600;
    color: var(--text-primary);
  }

  .empty-content p {
    margin: 0 0 8px 0;
    font-size: 14px;
    line-height: 1.5;
    max-width: 300px;
  }

  .empty-content p:last-child {
    margin: 0;
    font-weight: 600;
    color: var(--accent-color);
  }

  /* Scroll Trigger (invisible element for infinite scroll) */
  .scroll-trigger {
    visibility: hidden;
  }
  /* About Content */
  .about-content {
    max-width: 800px;
  }

  .creator-section {
    margin-bottom: 40px;
  }

  .creator-section h3 {
    margin: 0 0 16px 0;
    color: var(--text-primary);
    font-size: 18px;
  }

  .creator-card {
    display: flex;
    align-items: center;
    gap: 16px;
    padding: 20px;
    background: var(--background-secondary);
    border: 1px solid var(--border-color);
    border-radius: 12px;
    cursor: pointer;
    transition: all 0.2s;
  }

  .creator-card:hover {
    background: var(--background-hover);
    transform: translateY(-1px);
  }

  .creator-avatar {
    width: 64px;
    height: 64px;
    border-radius: 50%;
    object-fit: cover;
  }

  .creator-name-section {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .creator-info h4 {
    margin: 0 0 4px 0;
    color: var(--text-primary);
    font-size: 18px;
    font-weight: 600;
  }

  .creator-info p {
    margin: 0 0 8px 0;
    color: var(--text-secondary);
    font-size: 14px;
  }
  .creation-date-section {
    margin-bottom: 40px;
  }

  .creation-date-section h3 {
    margin: 0 0 16px 0;
    color: var(--text-primary);
    font-size: 18px;
  }

  .creation-date-info {
    padding: 16px;
    background: var(--background-secondary);
    border: 1px solid var(--border-color);
    border-radius: 12px;
  }

  .date-value {
    font-size: 16px;
    font-weight: 600;
    color: var(--text-primary);
  }

  .rules-list {
    list-style: none;
    padding: 0;
    margin: 0;
  }

  .rule-item {
    display: flex;
    gap: 12px;
    padding: 16px;
    border: 1px solid var(--border-color);
    border-radius: 12px;
    margin-bottom: 12px;
    background: var(--background-secondary);
  }

  .rule-number {
    width: 24px;
    height: 24px;
    border-radius: 50%;
    background: var(--accent-color);
    color: white;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 12px;
    font-weight: 700;
    flex-shrink: 0;
  }

  .rule-text {
    flex: 1;
    color: var(--text-primary);
    line-height: 1.5;
  }

  .moderators-list {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
    gap: 16px;
  }

  .moderator-item {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 16px;
    background: var(--background-secondary);
    border: 1px solid var(--border-color);
    border-radius: 12px;
    cursor: pointer;
    transition: all 0.2s;
  }

  .moderator-item:hover {
    background: var(--background-hover);
  }

  .moderator-avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    object-fit: cover;
  }

  .moderator-name-section {
    display: flex;
    align-items: center;
    gap: 4px;
  }

  .moderator-info h4 {
    margin: 0 0 4px 0;
    color: var(--text-primary);
    font-size: 16px;
  }

  .moderator-info p {
    margin: 0 0 4px 0;
    color: var(--text-secondary);
    font-size: 14px;
  }

  .moderator-role {
    color: var(--accent-color);
    font-size: 12px;
    font-weight: 600;
    text-transform: capitalize;
  }
  .rules-section,
  .moderators-section {
    margin-bottom: 40px;
  }

  .rules-section h3,
  .moderators-section h3 {
    margin: 0 0 16px 0;
    color: var(--text-primary);
    font-size: 18px;
  }

  /* Manage Members */
  .manage-content {
    max-width: 800px;
  }

  .join-requests-section h3 {
    margin: 0 0 20px 0;
    color: var(--text-primary);
    font-size: 20px;
  }
  .requests-list {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .request-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 16px;
    background: var(--background-secondary);
    border: 1px solid var(--border-color);
    border-radius: 12px;
    margin-bottom: 16px;
  }

  .request-user {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .user-avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    object-fit: cover;
  }

  .user-info h4 {
    margin: 0 0 4px 0;
    color: var(--text-primary);
    font-size: 16px;
  }

  .user-info p {
    margin: 0 0 4px 0;
    color: var(--text-secondary);
    font-size: 14px;
  }

  .request-actions {
    display: flex;
    gap: 8px;
  }

  .approve-btn {
    padding: 8px 16px;
    background: var(--success-color);
    color: white;
    border: none;
    border-radius: 8px;
    font-weight: 600;
    cursor: pointer;
    font-size: 14px;
  }
  .reject-btn {
    padding: 8px 16px;
    background: var(--error-color);
    color: white;
    border: none;
    border-radius: 8px;
    font-weight: 600;
    cursor: pointer;
    font-size: 14px;
    transition: background-color 0.2s ease;
  }

  .reject-btn:hover {
    background: var(--error-color);
    filter: brightness(0.9);
  }

  .loading-requests {
    display: flex;
    justify-content: center;
    padding: 40px;
  }

  /* Member Modal */ /* Thread wrapper button styles */
  .thread-wrapper {
    display: block;
    width: 100%;
    padding: 0;
    background: none;
    border: none;
    cursor: pointer;
    text-align: left;
  }

  .thread-wrapper:hover {
    background: var(--background-hover);
  }

  .thread-wrapper:focus {
    outline: 2px solid var(--accent-color);
    outline-offset: 2px;
  }

  /* Responsive Design */
  @media (max-width: 768px) {
    .community-header {
      flex-direction: column;
      align-items: center;
      text-align: center;
      padding: 0 16px;
      margin-top: -40px;
    }

    .community-avatar,
    .avatar-placeholder {
      width: 80px;
      height: 80px;
    }

    .avatar-placeholder {
      font-size: 32px;
    }

    .community-name {
      font-size: 24px;
    }

    .action-buttons {
      margin-left: 0;
      width: 100%;
      justify-content: center;
      padding-bottom: 16px;
    }

    .join-btn,
    .joined-status {
      width: 100%;
      justify-content: center;
      max-width: 300px;
    }

    .content-section {
      padding: 16px;
    }

    .tabs-nav {
      padding: 0 16px;
    }

    .media-grid {
      grid-template-columns: repeat(2, 1fr);
      gap: 12px;
    }

    .top-members-grid {
      grid-template-columns: 1fr;
    }
    .moderators-list {
      grid-template-columns: 1fr;
    }

    .request-item {
      flex-direction: column;
      align-items: stretch;
      gap: 16px;
    }

    .request-actions {
      justify-content: center;
    }
  }

  @media (max-width: 480px) {
    .media-grid {
      grid-template-columns: 1fr;
    }
  }
</style>

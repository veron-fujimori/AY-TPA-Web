<script lang="ts">
  import { onMount } from "svelte";
  import { navigate, useLocation } from "svelte-routing";
  import { debounce } from "lodash-es";
  import { authStore } from "@/stores/authStore";
  import { isReplyModalOpen, replyModalTargetThread } from "@/stores/uiStore";
  import {
    searchUsers,
    searchThreads,
    searchMedia,
    searchCommunities,
    getTrendingHashtags,
    getThreadsByHashtag,
    followUser,
    unfollowUser,
  } from "../../services/exploreApi";
  import { requestToJoinCommunity } from "../../services/communityApi";
  // Import components
  import AuthenticatedLayout from "@/components/shared/AuthenticatedLayout.svelte";
  import SearchBar from "@/components/explore/SearchBar.svelte";
  import Filters from "@/components/explore/Filters.svelte";
  import TabsNavigation from "@/components/explore/TabsNavigation.svelte";
  import TrendingTab from "@/components/explore/TrendingTab.svelte";
  import TopResults from "@/components/explore/TopResults.svelte";
  import LatestResults from "@/components/explore/LatestResults.svelte";
  import PeopleResults from "@/components/explore/PeopleResults.svelte";
  import MediaResults from "@/components/explore/MediaResults.svelte";
  import CommunitiesResults from "@/components/explore/CommunitiesResults.svelte";
  import CreateReplyModal from "@/components/home/main-side/CreateReplyModal.svelte";

  import type {
    SearchFilters,
    SearchResults,
    TrendingHashtag,
    UserProfile,
    ExploreTab,
    PaginationOption,
  } from "../../types/explore";
  import type { ThreadData } from "../../lib/types/thread";
  // Check if user is authenticated
  if (!$authStore.isAuthenticated) {
    navigate("/login");
  }

  // Get location for URL parameter handling
  const location = useLocation();

  // Search state
  let searchQuery = $state("");
  let isSearchFocused = $state(false);
  let recentSearches = $state<string[]>([]);
  let searchSuggestions = $state<UserProfile[]>([]);
  let showSuggestions = $state(false);
  let isHoveringDropdown = $state(false);
  let activeTab: ExploreTab = $state("trending");

  // Filters
  let filters: SearchFilters = $state({
    people: "everyone",
    categories: [],
  });

  // Search results
  let searchResults: SearchResults = $state({
    top: {
      users: [],
      threads: [],
      loading: false,
    },
    latest: {
      threads: [],
      loading: false,
      hasMore: true,
      page: 1,
    },
    people: {
      users: [],
      loading: false,
      hasMore: true,
      page: 1,
      limit: 25,
    },
    media: {
      items: [],
      loading: false,
      hasMore: true,
      page: 1,
    },
    communities: {
      communities: [],
      loading: false,
      hasMore: true,
      page: 1,
      limit: 25,
    },
  });

  // Trending state
  let trendingHashtags = $state<TrendingHashtag[]>([]);
  let trendingLoading = $state(false);
  let hashtagThreads = $state<ThreadData[]>([]);
  let selectedHashtag = $state<string>("");
  let hashtagLoading = $state(false);

  // Categories for filter
  let availableCategories = $state<string[]>([]);

  // Loading states
  let searchLoading = $state(false);
  let suggestionsLoading = $state(false); // Simplified reactive statement for showing suggestions
  $effect(() => {
    const shouldShow =
      (isSearchFocused || isHoveringDropdown) &&
      searchQuery.trim().length >= 1 &&
      searchSuggestions.length > 0;

    console.log("Effect: shouldShow =", shouldShow, {
      isSearchFocused,
      isHoveringDropdown,
      queryLength: searchQuery.trim().length,
      suggestionsCount: searchSuggestions.length,
    });

    showSuggestions = shouldShow;
  });

  // Watch for URL changes
  $effect(() => {
    if ($location.search) {
      checkUrlParameters();
    }
  });

  // Infinite scroll
  let scrollTrigger = $state<HTMLElement>();
  let observer: IntersectionObserver;

  // Local storage key for recent searches
  const RECENT_SEARCHES_KEY = "explore_recent_searches";
  const MAX_RECENT_SEARCHES = 3;
  onMount(() => {
    loadRecentSearches();
    loadTrendingHashtags();
    loadCategories();
    setupInfiniteScroll();

    // Check for URL parameters
    checkUrlParameters();

    return () => {
      if (observer) {
        observer.disconnect();
      }
    };
  });

  function checkUrlParameters() {
    const urlParams = new URLSearchParams($location.search);
    const hashtagParam = urlParams.get("hashtag");
    const queryParam = urlParams.get("q");

    if (hashtagParam) {
      // Handle hashtag parameter

      handleHashtagFromUrl(hashtagParam);
    } else if (queryParam) {
      // Handle search query parameter

      searchQuery = queryParam;
      activeTab = "top";
      handleSearch(
        new CustomEvent("search", { detail: { query: queryParam } })
      );
    }
  }

  async function handleHashtagFromUrl(hashtag: string) {
    try {


      // Set to trending tab and clear search
      activeTab = "trending";
      searchQuery = "";      // Load hashtag threads
      hashtagLoading = true;
      selectedHashtag = hashtag;      const response = await getThreadsByHashtag(hashtag);

      console.log("✅ [ExplorePage] Raw response:", response);
      console.log("📦 [ExplorePage] Response data:", response.data);      // Handle both nested and flat response structures
      let threads = [];
      console.log("🔍 [ExplorePage] Checking response structure...");
      console.log("🔍 [ExplorePage] response.data:", response.data);
      console.log("🔍 [ExplorePage] response.data.data:", response.data.data);
      console.log("🔍 [ExplorePage] response.data.data exists?", !!response.data.data);
      console.log("🔍 [ExplorePage] response.data.data.threads exists?", !!(response.data.data && response.data.data.threads));
      console.log("🔍 [ExplorePage] response.data.threads exists?", !!response.data.threads);
      
      if (response.data.data && response.data.data.threads) {
        // Nested structure: response.data.data.threads
        console.log("📊 [ExplorePage] Using NESTED structure");
        console.log("🧵 [ExplorePage] Nested threads:", response.data.data.threads);
        threads = response.data.data.threads || [];
      } else if (response.data.threads) {
        // Flat structure: response.data.threads
        console.log("📊 [ExplorePage] Using FLAT structure");
        console.log("🧵 [ExplorePage] Flat threads:", response.data.threads);
        threads = response.data.threads || [];
      } else {
        console.log("❌ [ExplorePage] No threads found in response!");
        console.log("❌ [ExplorePage] Available keys in response.data:", Object.keys(response.data || {}));
        threads = [];
      }

      console.log("🔄 [ExplorePage] Processed threads:", threads);
      console.log("📏 [ExplorePage] Threads count:", threads.length);
      
      hashtagThreads = threads.sort(
        (a, b) => (b.likeCount || 0) - (a.likeCount || 0)
      );

      console.log("✨ [ExplorePage] Sorted hashtagThreads:", hashtagThreads);


    } catch (err) {
      console.error(
        "❌ [ExplorePage] Error loading hashtag threads from URL:",
        err
      );
    } finally {
      hashtagLoading = false;
    }
  }

  function loadRecentSearches() {
    try {
      const stored = localStorage.getItem(RECENT_SEARCHES_KEY);
      if (stored) {
        recentSearches = JSON.parse(stored);
      }
    } catch (err) {

      recentSearches = [];
    }
  }

  function saveRecentSearch(query: string) {
    if (!query.trim()) return;

    // Remove if already exists
    const filtered = recentSearches.filter((s) => s !== query);

    // Add to beginning
    const updated = [query, ...filtered].slice(0, MAX_RECENT_SEARCHES);

    recentSearches = updated;
    localStorage.setItem(RECENT_SEARCHES_KEY, JSON.stringify(updated));
  }

  function clearRecentSearches() {
    recentSearches = [];
    localStorage.removeItem(RECENT_SEARCHES_KEY);
  }

  async function loadTrendingHashtags() {
    try {
      trendingLoading = true;
      const response = await getTrendingHashtags();
      trendingHashtags = response.data.data.hashtags || [];
    } catch (err) {

      trendingHashtags = [];
    } finally {
      trendingLoading = false;
    }
  }

  async function loadCategories() {
    availableCategories = [
      "Technology",
      "Gaming",
      "Sports",
      "Music",
      "Art",
      "Science",
      "Politics",
      "Business",
      "Education",
      "Entertainment",
      "Food",
      "Travel",
    ];
  }
  const debouncedSearchSuggestions = debounce(async (query: string) => {


    if (!query.trim() || query.length < 1) {

      searchSuggestions = [];
      return;
    }

    // Check if this query is still relevant
    if (query !== searchQuery.trim()) {

      return;
    }

    try {
      suggestionsLoading = true;

      const response = await searchUsers(query, 1, 8, {
        people: "everyone",
        categories: [],
      });



      // Double-check that this query is still relevant after the API call
      if (query !== searchQuery.trim()) {

        return;
      } // Data users sudah di-transform di exploreApi.ts




      // Ambil users dari response.data.data.users sesuai struktur backend
      const users = response.data?.data?.users || [];
      searchSuggestions = users;
      console.log(
        "User suggestions set to:",
        searchSuggestions.length,
        "users"
      );

    } catch (err) {

      // Only clear suggestions if this query is still current
      if (query === searchQuery.trim()) {
        searchSuggestions = [];
      }
    } finally {
      suggestionsLoading = false;
    }
  }, 300);
  function handleSearchInput(event: CustomEvent<{ query: string }>) {
    searchQuery = event.detail.query;
    console.log(
      "handleSearchInput called with query:",
      searchQuery,
      "length:",
      searchQuery.length
    );

    if (searchQuery.trim() && searchQuery.length >= 1) {

      debouncedSearchSuggestions(searchQuery);
    } else {

      // Cancel any pending debounced call
      debouncedSearchSuggestions.cancel();
      searchSuggestions = [];
      suggestionsLoading = false;
    }
  }
  function handleSearch(event: CustomEvent<{ query: string }>) {
    const query = event.detail.query;



    if (!query.trim()) {

      return;
    }


    saveRecentSearch(query.trim());
    activeTab = "top";

    // Clear suggestions when performing actual search
    searchSuggestions = [];


    // Reset all search results
    searchResults = {
      top: { users: [], threads: [], loading: true },
      latest: { threads: [], loading: false, hasMore: true, page: 1 },
      people: { users: [], loading: false, hasMore: true, page: 1, limit: 25 },
      media: { items: [], loading: false, hasMore: true, page: 1 },
      communities: {
        communities: [],
        loading: false,
        hasMore: true,
        page: 1,
        limit: 25,
      },
    };


    try {
      searchLoading = true;

      loadTopResults();
    } catch (err) {

    } finally {
      searchLoading = false;

    }

  }
  function handleSelectSuggestion(event: CustomEvent<{ user: UserProfile }>) {

    // Clear states
    isSearchFocused = false;
    isHoveringDropdown = false;
    searchSuggestions = [];
    navigate(`/profile/${event.detail.user.username}`);
  }
  function handleSearchFocus() {
    console.log(
      "Search focused, query:",
      searchQuery,
      "suggestions:",
      searchSuggestions.length
    );
    isSearchFocused = true;

    // Trigger suggestions if we have a query but no suggestions yet
    if (
      searchQuery.trim() &&
      searchQuery.length >= 1 &&
      searchSuggestions.length === 0
    ) {

      debouncedSearchSuggestions(searchQuery);
    }
  }
  function handleSearchBlur() {


    // Simple delay to allow mouse interactions
    setTimeout(() => {
      if (!isHoveringDropdown) {
        isSearchFocused = false;
      }
    }, 150);
  }
  function handleDropdownMouseEnter() {

    isHoveringDropdown = true;
  }
  function handleDropdownMouseLeave() {

    isHoveringDropdown = false;
    // Simple delay to allow re-entry
    if (!isSearchFocused) {
      setTimeout(() => {
        if (!isSearchFocused && !isHoveringDropdown) {

        }
      }, 100);
    }
  }
  async function loadTopResults() {
    try {





      const [usersResponse, threadsResponse] = await Promise.all([
        searchUsers(searchQuery, 1, 3, filters),
        searchThreads(searchQuery, 1, 10, filters, "relevance"),
      ]);





      console.log(
        "usersResponse.data.data.users:",
        usersResponse.data?.data?.users
      );





      console.log(
        "threadsResponse.data.data.threads:",
        threadsResponse.data?.data?.threads
      );

      const sortedUsers = (usersResponse.data.data.users || [])
        .sort((a, b) => (b.followerCount || 0) - (a.followerCount || 0))
        .slice(0, 3);



      const threads = threadsResponse.data.data.threads || [];


      searchResults.top = {
        users: sortedUsers,
        threads: threads,
        loading: false,
      };




    } catch (err) {


      searchResults.top.loading = false;
    }
  }
  async function loadLatestResults() {
    if (searchResults.latest.loading || !searchResults.latest.hasMore) return;

    try {
      searchResults.latest.loading = true;
      const response = await searchThreads(
        searchQuery,
        searchResults.latest.page,
        15,
        filters,
        "latest"
      );

      if (searchResults.latest.page === 1) {
        searchResults.latest.threads = response.data.data.threads || [];
      } else {
        searchResults.latest.threads = [
          ...searchResults.latest.threads,
          ...(response.data.data.threads || []),
        ];
      }

      searchResults.latest.hasMore = response.data.data.hasMore;
      searchResults.latest.page++;
    } catch (err) {

    } finally {
      searchResults.latest.loading = false;
    }
  }
  async function loadPeopleResults() {
    if (searchResults.people.loading || !searchResults.people.hasMore) return;

    try {
      searchResults.people.loading = true;
      const response = await searchUsers(
        searchQuery,
        searchResults.people.page,
        searchResults.people.limit,
        filters
      );

      if (searchResults.people.page === 1) {
        searchResults.people.users = response.data.data.users || [];
      } else {
        searchResults.people.users = [
          ...searchResults.people.users,
          ...(response.data.data.users || []),
        ];
      }

      searchResults.people.hasMore = response.data.data.hasMore;
      searchResults.people.page++;
    } catch (err) {

    } finally {
      searchResults.people.loading = false;
    }
  }
  async function loadMediaResults() {
    if (searchResults.media.loading || !searchResults.media.hasMore) return;

    try {
      searchResults.media.loading = true;
      const response = await searchMedia(
        searchQuery,
        searchResults.media.page,
        15,
        filters
      );

      if (searchResults.media.page === 1) {
        searchResults.media.items = response.data.data.media || [];
      } else {
        searchResults.media.items = [
          ...searchResults.media.items,
          ...(response.data.data.media || []),
        ];
      }

      searchResults.media.hasMore = response.data.data.hasMore;
      searchResults.media.page++;
    } catch (err) {

    } finally {
      searchResults.media.loading = false;
    }
  }
  async function loadCommunityResults() {
    if (searchResults.communities.loading || !searchResults.communities.hasMore)
      return;

    try {
      searchResults.communities.loading = true;
      const response = await searchCommunities(
        searchQuery,
        searchResults.communities.page,
        searchResults.communities.limit,
        filters
      );

      if (searchResults.communities.page === 1) {
        searchResults.communities.communities =
          response.data.data.communities || [];
      } else {
        searchResults.communities.communities = [
          ...searchResults.communities.communities,
          ...(response.data.data.communities || []),
        ];
      }

      searchResults.communities.hasMore = response.data.data.hasMore;
      searchResults.communities.page++;
    } catch (err) {

    } finally {
      searchResults.communities.loading = false;
    }
  }

  async function handleTabChange(event: CustomEvent<{ tab: ExploreTab }>) {
    const tab = event.detail.tab;

    if (activeTab === tab) return;

    activeTab = tab;

    if (!searchQuery.trim()) {
      if (tab === "trending") {
        await loadTrendingHashtags();
      }
      return;
    }

    switch (tab) {
      case "top":
        if (
          searchResults.top.users.length === 0 &&
          searchResults.top.threads.length === 0
        ) {
          await loadTopResults();
        }
        break;
      case "latest":
        if (searchResults.latest.threads.length === 0) {
          await loadLatestResults();
        }
        break;
      case "people":
        if (searchResults.people.users.length === 0) {
          await loadPeopleResults();
        }
        break;
      case "media":
        if (searchResults.media.items.length === 0) {
          await loadMediaResults();
        }
        break;
      case "communities":
        if (searchResults.communities.communities.length === 0) {
          await loadCommunityResults();
        }
        break;
    }
  }
  async function handleHashtagClick(event: CustomEvent<{ hashtag: string }>) {
    const hashtag = event.detail.hashtag;


    // Update URL with hashtag parameter for consistent behavior
    const cleanTag = hashtag.startsWith("#") ? hashtag.substring(1) : hashtag;
    navigate(`/explore?hashtag=${encodeURIComponent(cleanTag)}`);    try {
      hashtagLoading = true;
      selectedHashtag = hashtag;      const response = await getThreadsByHashtag(hashtag);

      console.log("✅ [handleHashtagClick] Raw response:", response);
      console.log("📦 [handleHashtagClick] Response data:", response.data);      // Handle both nested and flat response structures
      let threads = [];
      console.log("🔍 [handleHashtagClick] Checking response structure...");
      console.log("🔍 [handleHashtagClick] response.data:", response.data);
      console.log("🔍 [handleHashtagClick] response.data.data:", response.data.data);
      console.log("🔍 [handleHashtagClick] response.data.data exists?", !!response.data.data);
      console.log("🔍 [handleHashtagClick] response.data.data.threads exists?", !!(response.data.data && response.data.data.threads));
      console.log("🔍 [handleHashtagClick] response.data.threads exists?", !!response.data.threads);
      
      if (response.data.data && response.data.data.threads) {
        // Nested structure: response.data.data.threads
        console.log("📊 [handleHashtagClick] Using NESTED structure");
        console.log("🧵 [handleHashtagClick] Nested threads:", response.data.data.threads);
        threads = response.data.data.threads || [];
      } else if (response.data.threads) {
        // Flat structure: response.data.threads
        console.log("📊 [handleHashtagClick] Using FLAT structure");
        console.log("🧵 [handleHashtagClick] Flat threads:", response.data.threads);
        threads = response.data.threads || [];
      } else {
        console.log("❌ [handleHashtagClick] No threads found in response!");
        console.log("❌ [handleHashtagClick] Available keys in response.data:", Object.keys(response.data || {}));
        threads = [];
      }

      console.log("🔄 [handleHashtagClick] Processed threads:", threads);
      console.log("📏 [handleHashtagClick] Threads count:", threads.length);
      
      hashtagThreads = threads.sort(
        (a, b) => (b.likeCount || 0) - (a.likeCount || 0)
      );

      console.log("✨ [handleHashtagClick] Sorted hashtagThreads:", hashtagThreads);


    } catch (err) {

    } finally {
      hashtagLoading = false;
    }
  }
  function handleBackToTrending() {
    selectedHashtag = "";
    hashtagThreads = [];
    // Navigate back to explore page without parameters
    navigate("/explore");
  }

  // Thread interaction handlers
  function handleThreadLikeUpdated(
    event: CustomEvent<{
      threadId: string;
      isLiked: boolean;
      likeCount: number;
    }>
  ) {
    const { threadId, isLiked, likeCount } = event.detail;

    hashtagThreads = hashtagThreads.map((thread) =>
      thread.id === threadId ? { ...thread, isLiked, likeCount } : thread
    );

    searchResults.top.threads = searchResults.top.threads.map((thread) =>
      thread.id === threadId ? { ...thread, isLiked, likeCount } : thread
    );
    searchResults.latest.threads = searchResults.latest.threads.map((thread) =>
      thread.id === threadId ? { ...thread, isLiked, likeCount } : thread
    );
  }

  function handleThreadRepostUpdated(
    event: CustomEvent<{
      threadId: string;
      isReposted: boolean;
      repostCount: number;
    }>
  ) {
    const { threadId, isReposted, repostCount } = event.detail;

    hashtagThreads = hashtagThreads.map((thread) =>
      thread.id === threadId ? { ...thread, isReposted, repostCount } : thread
    );

    searchResults.top.threads = searchResults.top.threads.map((thread) =>
      thread.id === threadId ? { ...thread, isReposted, repostCount } : thread
    );
    searchResults.latest.threads = searchResults.latest.threads.map((thread) =>
      thread.id === threadId ? { ...thread, isReposted, repostCount } : thread
    );
  }

  function handleThreadBookmarkUpdated(
    event: CustomEvent<{
      threadId: string;
      isBookmarked: boolean;
      bookmarkCount: number;
    }>
  ) {
    const { threadId, isBookmarked, bookmarkCount } = event.detail;

    hashtagThreads = hashtagThreads.map((thread) =>
      thread.id === threadId
        ? { ...thread, isBookmarked, bookmarkCount }
        : thread
    );

    searchResults.top.threads = searchResults.top.threads.map((thread) =>
      thread.id === threadId
        ? { ...thread, isBookmarked, bookmarkCount }
        : thread
    );
    searchResults.latest.threads = searchResults.latest.threads.map((thread) =>
      thread.id === threadId
        ? { ...thread, isBookmarked, bookmarkCount }
        : thread
    );
  }

  function handleThreadReplied(event: CustomEvent<{ threadId: string }>) {
    const { threadId } = event.detail;

    hashtagThreads = hashtagThreads.map((thread) =>
      thread.id === threadId
        ? {
            ...thread,
            hasReplied: true,
            replyCount: (thread.replyCount || 0) + 1,
          }
        : thread
    );

    searchResults.top.threads = searchResults.top.threads.map((thread) =>
      thread.id === threadId
        ? {
            ...thread,
            hasReplied: true,
            replyCount: (thread.replyCount || 0) + 1,
          }
        : thread
    );
    searchResults.latest.threads = searchResults.latest.threads.map((thread) =>
      thread.id === threadId
        ? {
            ...thread,
            hasReplied: true,
            replyCount: (thread.replyCount || 0) + 1,
          }
        : thread
    );
  }

  // Reply modal handlers
  function handleReplyModalClose() {
    isReplyModalOpen.set(false);
    replyModalTargetThread.set(null);
  }

  function handleReplyCreatedFromModal(
    event: CustomEvent<{ parentThreadId: string; replyCount?: number }>
  ) {
    const { parentThreadId, replyCount: newReplyCount } = event.detail;

    const updateReplyCount = (thread: ThreadData) => {
      if (thread.id === parentThreadId) {
        return {
          ...thread,
          hasReplied: true,
          replyCount:
            newReplyCount !== undefined
              ? newReplyCount
              : (thread.replyCount || 0) + 1,
        };
      }
      return thread;
    };

    hashtagThreads = hashtagThreads.map(updateReplyCount);
    searchResults.top.threads = searchResults.top.threads.map(updateReplyCount);
    searchResults.latest.threads =
      searchResults.latest.threads.map(updateReplyCount);

    window.dispatchEvent(
      new CustomEvent("replyPosted", {
        detail: { parentThreadId, replyCount: newReplyCount },
      })
    );

    handleReplyModalClose();
  }

  async function handleFollowUser(
    event: CustomEvent<{ userId: string; isFollowing: boolean }>
  ) {
    const { userId, isFollowing } = event.detail;

    try {
      if (isFollowing) {
        await unfollowUser(userId);
      } else {
        await followUser(userId);
      }

      const updateUser = (user: UserProfile) => {
        if (user.id === userId) {
          user.isFollowing = !isFollowing;
          user.followerCount += isFollowing ? -1 : 1;
        }
      };

      searchResults.top.users.forEach(updateUser);
      searchResults.people.users.forEach(updateUser);
    } catch (err) {

    }
  }

  async function handleJoinCommunity(
    event: CustomEvent<{ communityId: string }>
  ) {
    const communityId = event.detail.communityId;

    try {
      await requestToJoinCommunity({ community_id: communityId });

      const community = searchResults.communities.communities.find(
        (c) => c.id === communityId
      );
      if (community) {
        community.joinStatus = "pending";
      }
    } catch (err) {

    }
  }

  function setupInfiniteScroll() {
    observer = new IntersectionObserver(
      (entries) => {
        const target = entries[0];
        if (target.isIntersecting && searchQuery.trim()) {
          switch (activeTab) {
            case "latest":
              loadLatestResults();
              break;
            case "people":
              loadPeopleResults();
              break;
            case "media":
              loadMediaResults();
              break;
            case "communities":
              loadCommunityResults();
              break;
          }
        }
      },
      {
        root: null,
        rootMargin: "100px",
        threshold: 0.1,
      }
    );
  }

  $effect(() => {
    if (scrollTrigger && observer) {
      observer.observe(scrollTrigger);
    }
  });

  function navigateToProfile(username: string) {
    navigate(`/profile/${username}`);
  }

  function navigateToThread(threadId: string) {
    navigate(`/thread/${threadId}`);
  }

  function navigateToCommunity(communityId: string) {
    navigate(`/community/${communityId}`);
  }

  function handleFiltersChange(event: CustomEvent<{ filters: SearchFilters }>) {
    filters = event.detail.filters;

    if (searchQuery.trim()) {
      searchResults.top.loading = true;
      searchResults.latest.page = 1;
      searchResults.people.page = 1;
      searchResults.media.page = 1;
      searchResults.communities.page = 1;

      searchResults.top.users = [];
      searchResults.top.threads = [];
      searchResults.latest.threads = [];
      searchResults.people.users = [];
      searchResults.media.items = [];
      searchResults.communities.communities = [];

      if (activeTab === "top") {
        loadTopResults();
      } else if (activeTab === "latest") {
        loadLatestResults();
      } else if (activeTab === "people") {
        loadPeopleResults();
      } else if (activeTab === "media") {
        loadMediaResults();
      } else if (activeTab === "communities") {
        loadCommunityResults();
      }
    }
  }

  function handleChangePeopleLimit(
    event: CustomEvent<{ limit: PaginationOption }>
  ) {
    searchResults.people.limit = event.detail.limit;
    searchResults.people.page = 1;
    searchResults.people.users = [];
    loadPeopleResults();
  }

  function handleChangeCommunityLimit(
    event: CustomEvent<{ limit: PaginationOption }>
  ) {
    searchResults.communities.limit = event.detail.limit;
    searchResults.communities.page = 1;
    searchResults.communities.communities = [];
    loadCommunityResults();
  }
</script>

<svelte:head>
  <title>Explore - AY Forum</title>
</svelte:head>

<!-- Reply Modal -->
<CreateReplyModal
  isOpen={$isReplyModalOpen}
  mode="reply"
  targetThreadForReply={$replyModalTargetThread}
  on:close={handleReplyModalClose}
  on:replyCreated={handleReplyCreatedFromModal}
/>

<AuthenticatedLayout>
  {#snippet children()}
    <div class="explore-page">
      <!-- Search Section -->
      <div class="search-section">
        <SearchBar
          bind:searchQuery
          bind:recentSearches
          bind:searchSuggestions
          bind:showSuggestions
          bind:isSearchFocused
          bind:suggestionsLoading
          on:search={handleSearch}
          on:searchInput={handleSearchInput}
          on:selectSuggestion={handleSelectSuggestion}
          on:focus={handleSearchFocus}
          on:blur={handleSearchBlur}
          on:dropdownMouseEnter={handleDropdownMouseEnter}
          on:dropdownMouseLeave={handleDropdownMouseLeave}
        />
      </div>

      <!-- Filters Section -->
      {#if searchQuery.trim()}
        <Filters
          bind:filters
          bind:availableCategories
          on:change={handleFiltersChange}
        />
      {/if}

      <!-- Tabs Navigation -->
      <TabsNavigation
        bind:activeTab
        bind:searchQuery
        on:change={handleTabChange}
      />

      <!-- Content Section -->
      <div class="content-section">
        {#if !searchQuery.trim() && activeTab === "trending"}
          <!-- Trending Tab -->
          <TrendingTab
            bind:trendingHashtags
            bind:trendingLoading
            bind:hashtagThreads
            bind:selectedHashtag
            bind:hashtagLoading
            on:hashtagClick={handleHashtagClick}
            on:navigateToThread={({ detail }) =>
              navigateToThread(detail.threadId)}
            on:backToTrending={handleBackToTrending}
            on:likeUpdated={handleThreadLikeUpdated}
            on:repostUpdated={handleThreadRepostUpdated}
            on:bookmarkUpdated={handleThreadBookmarkUpdated}
            on:replied={handleThreadReplied}
          />
        {:else if searchQuery.trim()}
          <!-- Search Results -->
          {#if activeTab === "top"}
            <TopResults
              users={searchResults.top.users}
              threads={searchResults.top.threads}
              loading={searchResults.top.loading}
              {searchQuery}
              on:viewAllPeople={() =>
                handleTabChange(
                  new CustomEvent("change", { detail: { tab: "people" } })
                )}
              on:navigateToProfile={({ detail }) =>
                navigateToProfile(detail.username)}
              on:navigateToThread={({ detail }) =>
                navigateToThread(detail.threadId)}
              on:likeUpdated={handleThreadLikeUpdated}
              on:repostUpdated={handleThreadRepostUpdated}
              on:bookmarkUpdated={handleThreadBookmarkUpdated}
              on:replied={handleThreadReplied}
            />
          {:else if activeTab === "latest"}
            <LatestResults
              threads={searchResults.latest.threads}
              loading={searchResults.latest.loading}
              loadingMore={searchResults.latest.loading}
              {searchQuery}
              on:navigateToThread={({ detail }) =>
                navigateToThread(detail.threadId)}
              on:likeUpdated={handleThreadLikeUpdated}
              on:repostUpdated={handleThreadRepostUpdated}
              on:bookmarkUpdated={handleThreadBookmarkUpdated}
              on:replied={handleThreadReplied}
            />
          {:else if activeTab === "people"}
            <PeopleResults
              users={searchResults.people.users}
              loading={searchResults.people.loading}
              loadingMore={searchResults.people.loading}
              limit={searchResults.people.limit}
              {searchQuery}
              on:navigateToProfile={({ detail }) =>
                navigateToProfile(detail.username)}
              on:followUser={handleFollowUser}
              on:changePeopleLimit={handleChangePeopleLimit}
            />
          {:else if activeTab === "media"}
            <MediaResults
              media={searchResults.media.items}
              loading={searchResults.media.loading}
              loadingMore={searchResults.media.loading}
              {searchQuery}
              on:navigateToThread={({ detail }) =>
                navigateToThread(detail.threadId)}
            />
          {:else if activeTab === "communities"}
            <CommunitiesResults
              communities={searchResults.communities.communities}
              loading={searchResults.communities.loading}
              loadingMore={searchResults.communities.loading}
              limit={searchResults.communities.limit}
              {searchQuery}
              on:navigateToCommunity={({ detail }) =>
                navigateToCommunity(detail.communityId)}
              on:joinCommunity={handleJoinCommunity}
              on:changeCommunityLimit={handleChangeCommunityLimit}
            />
          {/if}
        {/if}
      </div>
      <!-- Infinite Scroll Trigger -->
      {#if searchQuery.trim() && (activeTab === "latest" || activeTab === "people" || activeTab === "media" || activeTab === "communities")}
        <div bind:this={scrollTrigger} class="scroll-trigger"></div>
      {/if}
    </div>
  {/snippet}
</AuthenticatedLayout>

<style>
  .explore-page {
    min-height: 100vh;
    background: var(--background-primary);
  }
  .page-container {
    display: flex;
    max-width: 1200px;
    margin: 0 auto;
    gap: 20px;
    padding: 20px;
  }
  /* Consistent sidebar wrapper styling */
  .left-sidebar-wrapper {
    width: 275px;
    flex-shrink: 0;
    height: 100vh;
    position: sticky;
    top: 0;
    overflow-y: auto;
    border-right: 1px solid var(--border-color, #e1e8ed);
  }

  .explore-container {
    flex: 1;
    min-width: 0; /* Allows flex item to shrink below its content size */
  }

  .search-section {
    margin-bottom: 24px;
  }

  .content-section {
    min-height: 400px;
  }
  .scroll-trigger {
    height: 1px;
    visibility: hidden;
  } /* Responsive layout matching other pages */
  @media (max-width: 768px) {
    .page-container {
      padding: 16px;
    }

    .left-sidebar-wrapper {
      display: none;
    }
  }
</style>

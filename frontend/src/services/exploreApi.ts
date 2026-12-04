import axios from "axios";
import { getTokens } from "@/lib/utils/auth";
import type {
  SearchFilters,
  SearchUsersResponse,
  SearchThreadsResponse,
  SearchMediaResponse,
  SearchCommunitiesResponse,
  TrendingHashtagsResponse,
  HashtagThreadsResponse,
  UserProfile,
} from "@/types/explore";

const API_URL = import.meta.env.VITE_API_BASE_URL || "http://localhost:8000";

const api = axios.create({
  baseURL: API_URL,
  headers: {
    "Content-Type": "application/json",
  },
});

api.interceptors.request.use((config) => {
  const tokens = getTokens();
  const accessToken = tokens?.accessToken;

  if (accessToken) {
    config.headers.Authorization = `Bearer ${accessToken}`;
  }
  return config;
});

api.interceptors.response.use(
  (response) => response,
  (error) => {
    return Promise.reject(error);
  }
);

function damerauLevenshteinDistance(str1: string, str2: string): number {
  const len1 = str1.length;
  const len2 = str2.length;

  const matrix: number[][] = [];

  for (let i = 0; i <= len1; i++) {
    matrix[i] = [];
    matrix[i][0] = i;
  }

  for (let j = 0; j <= len2; j++) {
    matrix[0][j] = j;
  }

  for (let i = 1; i <= len1; i++) {
    for (let j = 1; j <= len2; j++) {
      const cost = str1[i - 1] === str2[j - 1] ? 0 : 1;

      matrix[i][j] = Math.min(
        matrix[i - 1][j] + 1,
        matrix[i][j - 1] + 1,
        matrix[i - 1][j - 1] + cost
      );

      if (
        i > 1 &&
        j > 1 &&
        str1[i - 1] === str2[j - 2] &&
        str1[i - 2] === str2[j - 1]
      ) {
        matrix[i][j] = Math.min(matrix[i][j], matrix[i - 2][j - 2] + cost);
      }
    }
  }

  return matrix[len1][len2];
}

export async function searchUsers(
  query: string,
  page: number = 1,
  limit: number = 25,
  filters: SearchFilters
): Promise<{ data: SearchUsersResponse }> {
  const params = new URLSearchParams({
    q: query,
    page: page.toString(),
    limit: limit.toString(),
    people_filter: filters.people,
    categories: filters.categories.join(","),
  });

    const response = await api.get(`/explore/users?${params}`);
    return response;
}

export async function searchThreads(
  query: string,
  page: number = 1,
  limit: number = 15,
  filters: SearchFilters,
  sortBy: "relevance" | "latest" | "popularity" = "relevance"
): Promise<{ data: SearchThreadsResponse }> {
  const params = new URLSearchParams({
    q: query,
    page: page.toString(),
    limit: limit.toString(),
    sort: sortBy,
    people_filter: filters.people,
    categories: filters.categories.join(","),
  });

    const response = await api.get(`/explore/threads?${params}`);

    return response;
}

export async function searchMedia(
  query: string,
  page: number = 1,
  limit: number = 15,
  filters: SearchFilters
): Promise<{ data: SearchMediaResponse }> {
  const params = new URLSearchParams({
    q: query,
    page: page.toString(),
    limit: limit.toString(),
    people_filter: filters.people,
    categories: filters.categories.join(","),
  });

  return await api.get(`/explore/media?${params}`);
}

export async function searchCommunities(
  query: string,
  page: number = 1,
  limit: number = 25,
  filters: SearchFilters
): Promise<{ data: SearchCommunitiesResponse }> {
  const params = new URLSearchParams({
    q: query,
    page: page.toString(),
    limit: limit.toString(),
    categories: filters.categories.join(","),
  });
  const response = await api.get(`/explore/communities?${params}`);

  if (response.data.data && response.data.data.communities) {
    response.data.data.communities = response.data.data.communities
      .map((community: SearchCommunitiesResponse["communities"][0]) => ({
        ...community,
        relevanceScore: calculateCommunityRelevance(community, query),
      }))
      .sort(
        (
          a: SearchCommunitiesResponse["communities"][0] & {
            relevanceScore: number;
          },
          b: SearchCommunitiesResponse["communities"][0] & {
            relevanceScore: number;
          }
        ) => b.relevanceScore - a.relevanceScore
      );
  }

  return response;
}

export async function getTrendingHashtags(): Promise<{
  data: TrendingHashtagsResponse;
}> {
  try {
    console.log("🔍 Fetching trending hashtags...");
    const response = await api.get("/explore/trending/hashtags");
    console.log("📦 Trending hashtags response:", response);
    console.log("📊 Response data:", response.data);
    console.log("📋 Response data type:", typeof response.data);
    
    return response;
  } catch (error) {
    console.error("❌ Error fetching trending hashtags:", error);
    throw error;
  }
}

export async function getThreadsByHashtag(
  hashtag: string,
  page: number = 1,
  limit: number = 20
): Promise<{ data: HashtagThreadsResponse }> {
  const params = new URLSearchParams({
    hashtag,
    page: page.toString(),
    limit: limit.toString(),
  });

  try {
    console.log("🔍 Fetching threads for hashtag:", hashtag, "page:", page, "limit:", limit);
    console.log("📋 Request params:", params.toString());
    const response = await api.get(`/explore/hashtag/threads?${params}`);
    console.log("📦 Hashtag threads response:", response);
    console.log("📊 Response data:", response.data);
    console.log("📋 Response data type:", typeof response.data);
    
    // Check for nested structure
    if (response.data.data && response.data.data.threads) {
      console.log("🔄 Found NESTED structure (data.data.threads)");
      console.log("📏 Threads count (nested):", response.data.data.threads.length);
    } else if (response.data.threads) {
      console.log("🔄 Found FLAT structure (data.threads)");
      console.log("📏 Threads count (flat):", response.data.threads.length);
    } else {
      console.log("❌ No threads found in response!");
    }

    return response;
  } catch (error) {
    console.error("❌ Error fetching hashtag threads:", error);
    throw error;
  }
}

export async function followUser(userId: string): Promise<void> {
  await api.post(`/users/${userId}/follow`);
}

export async function unfollowUser(userId: string): Promise<void> {
  await api.delete(`/users/${userId}/follow`);
}

function calculateUserRelevance(user: UserProfile, query: string): number {
  const queryLower = query.toLowerCase();
  let score = 0;

  if (
    user.username.toLowerCase() === queryLower ||
    user.name.toLowerCase() === queryLower
  ) {
    score += 100;
  }

  if (
    user.username.toLowerCase().startsWith(queryLower) ||
    user.name.toLowerCase().startsWith(queryLower)
  ) {
    score += 80;
  }

  if (
    user.username.toLowerCase().includes(queryLower) ||
    user.name.toLowerCase().includes(queryLower)
  ) {
    score += 60;
  }

  const usernameDistance = damerauLevenshteinDistance(
    user.username.toLowerCase(),
    queryLower
  );
  const nameDistance = damerauLevenshteinDistance(
    user.name.toLowerCase(),
    queryLower
  );
  const minDistance = Math.min(usernameDistance, nameDistance);

  if (minDistance <= 2) {
    score += Math.max(0, 40 - minDistance * 10);
  }

  if (user.bio && user.bio.toLowerCase().includes(queryLower)) {
    score += 20;
  }

  score += Math.min(20, Math.log10((user.followerCount || 0) + 1) * 2);
  if (user.isVerified) {
    score += 10;
  }

  return score;
}

function calculateThreadRelevance(
  thread: SearchThreadsResponse["threads"][0],
  query: string
): number {
  const queryLower = query.toLowerCase();
  let score = 0;

  const content = thread.content.toLowerCase();
  const queryWords = queryLower.split(/\s+/);

  if (content.includes(queryLower)) {
    score += 100;
  }

  const matchedWords = queryWords.filter(
    (word) => word.length > 2 && content.includes(word)
  ).length;
  score += (matchedWords / queryWords.length) * 80;

  const hashtagRegex = /#\w+/g;
  const contentHashtags = content.match(hashtagRegex) || [];
  if (contentHashtags.length > 0) {
    const hashtagMatches = contentHashtags.filter(
      (tag: string) =>
        tag.toLowerCase().includes(queryLower) ||
        queryWords.some((word) => tag.toLowerCase().includes(word))
    ).length;
    score += hashtagMatches * 60;
  }

  if (
    thread.author.name.toLowerCase().includes(queryLower) ||
    thread.author.username.toLowerCase().includes(queryLower)
  ) {
    score += 40;
  }

  score += Math.min(20, Math.log10(thread.likeCount + 1) * 2);
  score += Math.min(10, Math.log10(thread.replyCount + 1));

  if (thread.author.isVerified) {
    score += 10;
  }

  const daysSinceCreated =
    (Date.now() - new Date(thread.createdAt).getTime()) / (1000 * 60 * 60 * 24);
  if (daysSinceCreated < 7) {
    score += Math.max(0, 10 - daysSinceCreated);
  }

  return score;
}

function calculateCommunityRelevance(
  community: SearchCommunitiesResponse["communities"][0],
  query: string
): number {
  const queryLower = query.toLowerCase();
  let score = 0;

  if (community.name.toLowerCase() === queryLower) {
    score += 100;
  }

  if (community.name.toLowerCase().includes(queryLower)) {
    score += 80;
  }

  if (
    community.description &&
    community.description.toLowerCase().includes(queryLower)
  ) {
    score += 60;
  }

  const nameDistance = damerauLevenshteinDistance(
    community.name.toLowerCase(),
    queryLower
  );
  if (nameDistance <= 3) {
    score += Math.max(0, 40 - nameDistance * 10);
  }

  score += Math.min(20, Math.log10(community.memberCount + 1) * 2);

  return score;
}

export function debounce<T extends (...args: unknown[]) => unknown>(
  func: T,
  delay: number
): (...args: Parameters<T>) => void {
  let timeoutId: NodeJS.Timeout;

  return (...args: Parameters<T>) => {
    clearTimeout(timeoutId);
    timeoutId = setTimeout(() => func(...args), delay);
  };
}

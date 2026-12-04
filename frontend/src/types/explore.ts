import type { ThreadData } from "@/lib/types/thread";

export interface SearchFilters {
  people: "following" | "verified" | "everyone";
  categories: string[];
}

export interface UserProfile {
  id: string;
  username: string;
  name: string;
  profilePicture?: string;
  bio?: string;
  isVerified: boolean;
  isFollowing: boolean;
  followerCount: number;
  followingCount: number;
}

export interface MediaAttachment {
  id: string;
  type: "image" | "video" | "gif";
  url: string;
  thumbnail?: string;
}

export interface MediaItem {
  id: string;
  type: "image" | "video" | "gif";
  url: string;
  thumbnail?: string;
  threadId: string;
  author: {
    username: string;
    name: string;
  };
}

export interface CommunitySearchResult {
  id: string;
  name: string;
  description: string;
  logo?: string;
  memberCount: number;
  joinStatus: "joined" | "pending" | "not_joined";
}

export interface TrendingHashtag {
  tag: string;
  threadCount: number;
  trending: boolean;
}

export interface SearchResults {
  top: {
    users: UserProfile[];
    threads: ThreadData[];
    loading: boolean;
  };
  latest: {
    threads: ThreadData[];
    loading: boolean;
    hasMore: boolean;
    page: number;
  };
  people: {
    users: UserProfile[];
    loading: boolean;
    hasMore: boolean;
    page: number;
    limit: PaginationOption;
  };
  media: {
    items: MediaItem[];
    loading: boolean;
    hasMore: boolean;
    page: number;
  };
  communities: {
    communities: CommunitySearchResult[];
    loading: boolean;
    hasMore: boolean;
    page: number;
    limit: PaginationOption;
  };
}

export type ExploreTab =
  | "trending"
  | "top"
  | "latest"
  | "people"
  | "media"
  | "communities";

export type PaginationOption = 25 | 30 | 35;


export interface SearchUsersResponse {
  users: UserProfile[];
  hasMore: boolean;
  total: number;
}

export interface SearchThreadsResponse {
  threads: ThreadData[];
  hasMore: boolean;
  total: number;
}

export interface SearchMediaResponse {
  media: MediaItem[];
  hasMore: boolean;
  total: number;
}

export interface SearchCommunitiesResponse {
  communities: CommunitySearchResult[];
  hasMore: boolean;
  total: number;
}

export interface TrendingHashtagsResponse {
  data: {
    hashtags: TrendingHashtag[];
  };
}

export interface HashtagThreadsResponse {
  data: {
    hashtag: string;
    threads: ThreadData[];
    total: number;
  } | {
    data: {
      hashtag: string;
      threads: ThreadData[];
      total: number;
    };
  };
}


export interface SearchUsersRequest {
  query: string;
  page: number;
  limit: number;
  filters: SearchFilters;
}

export interface SearchThreadsRequest {
  query: string;
  page: number;
  limit: number;
  filters: SearchFilters;
  sortBy: "relevance" | "latest" | "popularity";
}

export interface SearchMediaRequest {
  query: string;
  page: number;
  limit: number;
  filters: SearchFilters;
}

export interface SearchCommunitiesRequest {
  query: string;
  page: number;
  limit: number;
  filters: SearchFilters;
}

export interface GetHashtagThreadsRequest {
  hashtag: string;
  page?: number;
  limit?: number;
}


export interface DamerauLevenshteinOptions {
  caseSensitive?: boolean;
  maxDistance?: number;
}

export interface DebounceOptions {
  delay: number;
  immediate?: boolean;
}

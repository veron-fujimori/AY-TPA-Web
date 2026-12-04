import type { ThreadData } from "../lib/types/thread";

export interface Community {
  id: string;
  name: string;
  description: string;
  icon: string;
  banner: string;
  categories: string[];
  rules: string[];
  created_by: string;
  status: "pending" | "approved" | "rejected";
  member_count: number;
  created_at: string;
  updated_at: string;
  is_joined?: boolean;
  join_status?: string;
}

export interface CommunityMember {
  id: string;
  user_id: string;
  community_id: string;
  status: "pending" | "approved" | "rejected";
  role: "member" | "moderator" | "admin" | "creator";
  joined_at?: string;
  created_at: string;
  updated_at: string;
  user?: {
    id: string;
    username: string;
    name: string;
    profilePicture: string;
    isVerified: boolean;
  };
}

export interface CommunityListResponse {
  communities: Community[];
  total: number;
  page: number;
  limit: number;
  total_pages: number;
}

export interface CreateCommunityRequest {
  name: string;
  description: string;
  icon: string;
  banner: string;
  categories: string[];
  rules: string[];
}

export interface JoinCommunityRequest {
  community_id: string;
}

export interface CancelJoinRequest {
  community_id: string;
}

export interface SearchCommunitiesRequest {
  query?: string;
  categories?: string[];
  page?: number;
  page_size?: number;
}

export interface ApproveCommunityRequest {
  community_id: string;
  status: "approved" | "rejected";
}

export const PAGINATION_OPTIONS = [25, 30, 35] as const;
export type PaginationOption = (typeof PAGINATION_OPTIONS)[number];

export interface CommunityMemberDetails extends CommunityMember {
  user: {
    id: string;
    username: string;
    name: string;
    profilePicture: string;
    isVerified: boolean;
    followerCount: number;
  };
}

export interface CommunityMembersResponse {
  members: CommunityMemberDetails[];
  moderators: CommunityMemberDetails[];
  total: number;
  page: number;
  limit: number;
  hasMore: boolean;
}

export interface JoinRequest {
  id: string;
  user_id: string;
  community_id: string;
  status: "pending" | "approved" | "rejected";
  user: {
    id: string;
    username: string;
    name: string;
    profilePicture: string;
    isVerified: boolean;
  };
}

export interface JoinRequestsResponse {
  requests: JoinRequest[];
  total: number;
  page: number;
  limit: number;
  hasMore: boolean;
}

export interface CommunityStats {
  memberCount: number;
  moderatorCount: number;
  threadCount: number;
  totalEngagement: number;
  activeMembers: number;
}

export interface CommunityDetailResponse extends Community {
  creator: {
    id: string;
    username: string;
    name: string;
    profilePicture: string;
    isVerified: boolean;
  };
  moderators: Array<{
    id: string;
    role: string;
    user: {
      id: string;
      username: string;
      name: string;
      profilePicture: string;
      isVerified: boolean;
    };
  }>;
  stats: CommunityStats;
  userRole?: "member" | "moderator" | "admin" | "creator";
  canManageMembers?: boolean;
}

export interface TopMember {
  id: string;
  username: string;
  name: string;
  profilePicture: string;
  isVerified: boolean;
  followerCount: number;
  rank: number;
}

export interface TopMembersResponse {
  members: TopMember[];
}

export interface CommunityMedia {
  id: string;
  url: string;
  type: "image" | "video" | "gif";
  threadId: string;
  createdAt: string;
  author: {
    id: string;
    username: string;
    name: string;
    profilePicture: string;
  };
}

export interface CommunityMediaResponse {
  media: CommunityMedia[];
  hasMore: boolean;
  page: number;
}

export interface CommunityThreadsResponse {
  threads: ThreadData[];
  hasMore: boolean;
}

export interface ManageMemberRequest {
  userId: string;
  action: "promote" | "demote" | "remove";
}

export interface HandleJoinRequestRequest {
  requestId: string;
  action: "approve" | "reject";
}

export type CommunityTab =
  | "top"
  | "latest"
  | "media"
  | "about"
  | "manage-members";
export type MemberModalTab = "members" | "moderators";

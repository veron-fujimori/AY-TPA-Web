import axios from "axios";
import { getTokens } from "../lib/utils/auth";
import type {
  Community,
  CommunityListResponse,
  CreateCommunityRequest,
  JoinCommunityRequest,
  CancelJoinRequest,
  SearchCommunitiesRequest,
  ApproveCommunityRequest,
  PaginationOption,
  CommunityMembersResponse,
  TopMembersResponse,
  CommunityMediaResponse,
  JoinRequestsResponse,
  HandleJoinRequestRequest,
  ManageMemberRequest,
  CommunityDetailResponse,
  CommunityThreadsResponse,
} from "../types/community";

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

export async function getJoinedCommunities(
  page: number = 1,
  limit: PaginationOption = 25
): Promise<CommunityListResponse> {
  try {
    const response = await api.get(
      `/communities/joined?page=${page}&page_size=${limit}`
    );

    // Handle nested data structure: response.data.data
    const apiData = response.data.data;
    return {
      communities: apiData.communities || [],
      total: apiData.total_count || 0,
      total_pages: apiData.total_pages || 1,
      page: apiData.page || 1,
      limit: apiData.page_size || limit,
    };
  } catch (error) {
    if (axios.isAxiosError(error)) {
      throw new Error(
        `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`
      );
    }
    throw new Error(
      error instanceof Error
        ? error.message
        : "Failed to fetch joined communities"
    );
  }
}

export async function getPendingJoinRequests(
  page: number = 1,
  limit: PaginationOption = 30
): Promise<CommunityListResponse> {
  try {
    const response = await api.get(
      `/communities/pending-requests?page=${page}&page_size=${limit}`
    );

    // Handle nested data structure: response.data.data
    const apiData = response.data.data;
    return {
      communities: apiData.communities || [],
      total: apiData.total_count || 0,
      total_pages: apiData.total_pages || 1,
      page: apiData.page || 1,
      limit: apiData.page_size || limit,
    };
  } catch (error) {
    if (axios.isAxiosError(error)) {
      throw new Error(
        `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`
      );
    }
    throw new Error(
      error instanceof Error
        ? error.message
        : "Failed to fetch pending join requests"
    );
  }
}

export async function getAvailableCommunities(
  page: number = 1,
  limit: PaginationOption = 35
): Promise<CommunityListResponse> {
  try {
    const url = `/communities/available?page=${page}&page_size=${limit}`;
    console.log("🌐 Making API request to:", url);

    const response = await api.get(url);

    console.log("🚀 Raw API response:", {
      status: response.status,
      statusText: response.statusText,
      data: response.data,
      headers: response.headers,
    });

    // Handle nested data structure: response.data.data
    const apiData = response.data.data;
    console.log("📦 Extracted API data:", apiData);
    const result = {
      communities: apiData.communities || [],
      total: apiData.total_count || 0,
      total_pages: apiData.total_pages || 1,
      page: apiData.page || 1,
      limit: apiData.page_size || limit,
    };

    console.log("✅ Returning formatted result:", result);
    return result;
  } catch (error) {
    console.error("💥 API request failed:", error);
    if (axios.isAxiosError(error)) {
      console.error("📊 Axios error details:", {
        status: error.response?.status,
        statusText: error.response?.statusText,
        data: error.response?.data,
        message: error.message,
      });
      throw new Error(
        `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`
      );
    }
    throw new Error(
      error instanceof Error
        ? error.message
        : "Failed to fetch available communities"
    );
  }
}

export async function createCommunity(
  data: CreateCommunityRequest
): Promise<Community> {
  try {
    const response = await api.post("/communities", data);
    return response.data;
  } catch (error) {
    if (axios.isAxiosError(error)) {
      throw new Error(
        `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`
      );
    }
    throw new Error(
      error instanceof Error ? error.message : "Failed to create community"
    );
  }
}

export async function requestToJoinCommunity(
  data: JoinCommunityRequest
): Promise<void> {
  try {
    await api.post("/communities/join", data);
  } catch (error) {
    if (axios.isAxiosError(error)) {
      throw new Error(
        `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`
      );
    }
    throw new Error(
      error instanceof Error
        ? error.message
        : "Failed to request to join community"
    );
  }
}

export async function cancelJoinRequest(
  data: CancelJoinRequest
): Promise<void> {
  try {
    await api.delete(`/communities/join/${data.community_id}`);
  } catch (error) {
    if (axios.isAxiosError(error)) {
      throw new Error(
        `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`
      );
    }
    throw new Error(
      error instanceof Error ? error.message : "Failed to cancel join request"
    );
  }
}

export async function searchCommunities(
  data: SearchCommunitiesRequest
): Promise<CommunityListResponse> {
  try {
    const response = await api.post("/communities/search", data);

    // Handle nested data structure: response.data.data
    const apiData = response.data.data;
    return {
      communities: apiData.communities || [],
      total: apiData.total_count || 0,
      total_pages: apiData.total_pages || 1,
      page: apiData.page || 1,
      limit: apiData.page_size || data.page_size || 25,
    };
  } catch (error) {
    if (axios.isAxiosError(error)) {
      throw new Error(
        `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`
      );
    }
    throw new Error(
      error instanceof Error ? error.message : "Failed to search communities"
    );
  }
}

export async function getCommunityDetails(
  id: string
): Promise<{ data: CommunityDetailResponse }> {
  try {
    const response = await api.get(`/communities/${id}`);
    return response.data;
  } catch (error) {
    if (axios.isAxiosError(error)) {
      throw new Error(
        `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`
      );
    }
    throw new Error(
      error instanceof Error
        ? error.message
        : "Failed to fetch community details"
    );
  }
}

export async function approveCommunity(
  data: ApproveCommunityRequest
): Promise<void> {
  try {
    await api.post("/communities/approve", data);
  } catch (error) {
    if (axios.isAxiosError(error)) {
      throw new Error(
        `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`
      );
    }
    throw new Error(
      error instanceof Error ? error.message : "Failed to approve community"
    );
  }
}

export async function getPendingCommunities(
  page: number = 1,
  limit: PaginationOption = 25
): Promise<CommunityListResponse> {
  try {
    const response = await api.get(
      `/communities/pending?page=${page}&limit=${limit}`
    );
    return response.data;
  } catch (error) {
    if (axios.isAxiosError(error)) {
      throw new Error(
        `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`
      );
    }
    throw new Error(
      error instanceof Error
        ? error.message
        : "Failed to fetch pending communities"
    );
  }
}

export async function getCommunityMembers(
  communityId: string,
  page: number = 1,
  limit: PaginationOption = 25,
  role?: "member" | "moderator" | "all",
  search?: string
): Promise<{ data: CommunityMembersResponse }> {
  try {
    const params = new URLSearchParams({
      page: page.toString(),
      page_size: limit.toString(),
    });

    if (role && role !== "all") {
      params.append("role", role);
    }

    if (search && search.trim()) {
      params.append("search", search.trim());
    }

    const response = await api.get(
      `/communities/${communityId}/members?${params}`
    );
    return response.data;
  } catch (error: unknown) {
    if (axios.isAxiosError(error)) {
      throw new Error(
        `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`
      );
    }
    throw new Error(
      error instanceof Error
        ? error.message
        : "Failed to fetch community members"
    );
  }
}

export async function getCommunityThreads(
  communityId: string,
  page: number = 1,
  limit: number = 10,
  sortBy: "top" | "latest" = "latest"
): Promise<{ data: CommunityThreadsResponse }> {
  try {
    const response = await api.get(
      `/communities/${communityId}/threads?page=${page}&limit=${limit}&sort=${sortBy}`
    );
    return response.data;
  } catch (error: unknown) {
    if (axios.isAxiosError(error)) {
      throw new Error(
        `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`
      );
    }
    throw new Error(
      error instanceof Error
        ? error.message
        : "Failed to fetch community threads"
    );
  }
}

export async function getCommunityTopMembers(
  communityId: string
): Promise<{ data: TopMembersResponse }> {
  try {
    const response = await api.get(`/communities/${communityId}/top-members`);
    return response.data;
  } catch (error: unknown) {
    if (axios.isAxiosError(error)) {
      throw new Error(
        `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`
      );
    }
    throw new Error(
      error instanceof Error ? error.message : "Failed to fetch top members"
    );
  }
}

export async function getCommunityMedia(
  communityId: string,
  page: number = 1,
  limit: number = 12
): Promise<{ data: CommunityMediaResponse }> {
  try {
    const response = await api.get(
      `/communities/${communityId}/media?page=${page}&limit=${limit}`
    );
    return response.data;
  } catch (error: unknown) {
    if (axios.isAxiosError(error)) {
      throw new Error(
        `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`
      );
    }
    throw new Error(
      error instanceof Error ? error.message : "Failed to fetch community media"
    );
  }
}

export async function getJoinRequests(
  communityId: string,
  page: number = 1,
  limit: number = 25
): Promise<{ data: JoinRequestsResponse }> {
  try {
    const response = await api.get(
      `/communities/${communityId}/join-requests?page=${page}&limit=${limit}`
    );
    return response.data;
  } catch (error: unknown) {
    if (axios.isAxiosError(error)) {
      throw new Error(
        `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`
      );
    }
    throw new Error(
      error instanceof Error ? error.message : "Failed to fetch join requests"
    );
  }
}

export async function handleJoinRequest(
  communityId: string,
  data: HandleJoinRequestRequest
): Promise<void> {
  try {
    await api.post(`/communities/${communityId}/join-requests/handle`, data);
  } catch (error: unknown) {
    if (axios.isAxiosError(error)) {
      throw new Error(
        `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`
      );
    }
    throw new Error(
      error instanceof Error ? error.message : "Failed to handle join request"
    );
  }
}

export async function manageCommunityMember(
  communityId: string,
  data: ManageMemberRequest
): Promise<void> {
  try {
    await api.post(`/communities/${communityId}/manage-member`, data);
  } catch (error: unknown) {
    if (axios.isAxiosError(error)) {
      throw new Error(
        `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`
      );
    }
    throw new Error(
      error instanceof Error ? error.message : "Failed to manage member"
    );
  }
}

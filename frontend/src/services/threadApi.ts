import { getTokens } from "@/lib/utils/auth";
import type { ThreadData, ThreadPoll } from "@/lib/types/thread";

const API_BASE_URL =
  import.meta.env.VITE_API_BASE_URL || "http://localhost:8000";

interface ApiAuthor {
  id: string;
  name: string;
  username: string;
  profilePicture?: string;
  isVerified?: boolean;
}

interface ApiCommunity {
  id: string;
  name: string;
}

interface ApiPoll {
  id: string;
  question: string;
  options: Array<{ id: string; text: string; votes: number }>;
  status: "ACTIVE" | "CLOSED";
  expiresAt?: string;
  totalVotes?: number;
  userVotedOptionIndex?: number;
}

interface ApiCategory {
  id: string;
  name: string;
}

interface ApiThreadData {
  id: string;
  content?: string;
  mediaUrls?: string[];
  author: ApiAuthor;
  createdAt: string;
  publishedAt?: string;
  replySetting?: "EVERYONE" | "ACCOUNTS_YOU_FOLLOW" | "VERIFIED_ACCOUNTS";
  categories?: ApiCategory[];
  likeCount?: number;
  replyCount?: number;
  repostCount?: number;
  bookmarkCount?: number;
  isLiked?: boolean;
  isBookmarked?: boolean;
  isReposted?: boolean;
  hasReplied?: boolean;
  isAdvertisement?: boolean;
  isPinned?: boolean;
  poll?: ApiPoll;
  community?: ApiCommunity;
  isPinnedByAuthor?: boolean;
  isRepostType?: boolean;
  reposter?: ApiAuthor;
  originalThread?: ApiThreadData;
  parentThreadId?: string;
  parentThreadAuthor?: ApiAuthor;
}

interface CreateThreadData {
  content: string;
  mediaUrls?: string[];
  communityId?: string;
  categories?: string[];
  poll?: {
    question: string;
    options: string[];
    expiresIn?: number;
  };
  replySetting?: "EVERYONE" | "ACCOUNTS_YOU_FOLLOW" | "VERIFIED_ACCOUNTS";
}

export interface FeedResponse {
  threads: ThreadData[];
  hasMore: boolean;
}

export interface CreateReplyPayload {
  content: string;
  mediaUrls?: string[];
}

export async function fetchThreads(
  feedType: "for-you" | "following",
  page: number = 1,
  limit: number = 20
): Promise<FeedResponse> {
  const tokens = getTokens();
  if (!tokens.accessToken) {
    throw new Error("Unauthorized");
  }

  let url = `${API_BASE_URL}/threads?page=${page}&limit=${limit}`;
  if (feedType === "following") {
    url = `${API_BASE_URL}/threads/following?page=${page}&limit=${limit}`;
  }

  try {
    const response = await fetch(url, {
      method: "GET",
      headers: {
        Authorization: `Bearer ${tokens.accessToken}`,
        Accept: "application/json",
      },
    });

    if (!response.ok) {
      let errorMsg = `Fetch failed: ${response.status} ${response.statusText}`;
      try {
        const errData = await response.json();
        errorMsg = errData.error || errData.message || errorMsg;
      } catch {
        throw new Error(errorMsg);
      }
    }
    const data = await response.json();

    if (
      data &&
      typeof data === "object" &&
      data.data &&
      typeof data.data === "object" &&
      Array.isArray(data.data.threads) &&
      typeof data.data.hasMore === "boolean"
    ) {
      const threadsDataFromApi = data.data.threads;
      const hasMoreDataFromApi = data.data.hasMore;

      const threads = threadsDataFromApi.map(
        (thread: ApiThreadData): ThreadData => {
          let parentThreadAuthor = undefined;
          if (thread.parentThreadAuthor) {
            parentThreadAuthor = thread.parentThreadAuthor;
          } else if (
            thread.parentThreadId &&
            thread.originalThread &&
            thread.originalThread.author
          ) {
            parentThreadAuthor = thread.originalThread.author;
          }
          return {
            id: thread.id,
            content: thread.content || "",
            mediaUrls: Array.isArray(thread.mediaUrls) ? thread.mediaUrls : [],
            author: thread.author,
            createdAt: thread.createdAt,
            publishedAt: thread.publishedAt,
            replySetting: thread.replySetting,
            categories: thread.categories,
            likeCount: thread.likeCount,
            replyCount: thread.replyCount,
            repostCount: thread.repostCount,
            bookmarkCount: thread.bookmarkCount,
            isLiked: thread.isLiked,
            isBookmarked: thread.isBookmarked,
            isReposted: thread.isReposted,
            hasReplied: thread.hasReplied,
            isAdvertisement: thread.isAdvertisement,
            isPinned: thread.isPinned,
            poll: thread.poll,
            community: thread.community,
            isPinnedByAuthor: thread.isPinnedByAuthor,
            isRepostType: thread.isRepostType,
            reposter: thread.reposter,
            originalThread: thread.originalThread,
            parentThreadId: thread.parentThreadId,
            parentThreadAuthor,
          } as ThreadData;
        }
      );

      return { threads, hasMore: hasMoreDataFromApi };
    } else {
      throw new Error("Invalid data structure received from API.");
    }
  } catch {
    throw new Error("Failed to fetch threads.");
  }
}

export async function fetchThreadDetail(
  threadId: string
): Promise<ThreadData | null> {
  const tokens = getTokens();
  if (!tokens.accessToken) {
    throw new Error("Unauthorized");
  }

  const url = `${API_BASE_URL}/threads/${threadId}`;

  try {
    const response = await fetch(url, {
      method: "GET",
      headers: {
        Authorization: `Bearer ${tokens.accessToken}`,
        Accept: "application/json",
      },
    });

    if (!response.ok) {
      let errorMsg = `Fetch failed: ${response.status} ${response.statusText}`;
      try {
        const errData = await response.json();
        errorMsg = errData.error || errData.message || errorMsg;
      } catch {
        throw new Error(errorMsg);
      }
    }

    const responseData = await response.json();
    if (!responseData?.data || typeof responseData.data !== "object") {
      throw new Error("Invalid response format");
    }

    return mapApiThreadToThreadData(responseData.data);
  } catch {
    throw new Error("Failed to fetch thread detail.");
  }
}
export async function fetchThreadReplies(
  threadId: string,
  page = 1,
  limit = 20
) {
  try {
    const tokens = getTokens();
    const accessToken = tokens?.accessToken;

    const response = await fetch(
      `${API_BASE_URL}/threads/${threadId}/replies?page=${page}&limit=${limit}`,
      {
        method: "GET",
        headers: {
          "Content-Type": "application/json",
          Authorization: accessToken ? `Bearer ${accessToken}` : "",
        },
      }
    );

    const data = await response.json();
    if (!response.ok) {
      throw new Error(data.message || "Failed to fetch thread replies");
    }

    return {
      status: "success",
      data: {
        replies: data.data.replies || [],
        hasMore: data.data.hasMore || false,
        total: data.data.total || 0,
      },
    };
  } catch (error) {
    return {
      status: "error",
      error:
        error instanceof Error
          ? error.message
          : "Failed to fetch thread replies",
    };
  }
}

export interface InteractionApiResponse {
  success?: boolean;
  message?: string;
  likeCount?: number;
  repostCount?: number;
  bookmarkCount?: number;
  isLiked?: boolean;
  isBookmarked?: boolean;
  isReposted?: boolean;
  pollResults?: ThreadPoll;
}
export type InteractionAction =
  | "LIKE"
  | "UNLIKE"
  | "REPOST"
  | "UNREPOST"
  | "BOOKMARK"
  | "UNBOOKMARK"
  | "VOTE";

export async function interactWithTarget(
  targetId: string,
  action: InteractionAction,
  targetType: "THREAD" | "REPLY",
  optionIndex?: number
): Promise<InteractionApiResponse | void> {
  const tokens = getTokens();
  if (!tokens.accessToken) throw new Error("Unauthorized: Login required.");
  if (!targetId) throw new Error("Target ID required.");

  let url = "";
  if (targetType === "THREAD") {
    url = `${API_BASE_URL}/threads/${targetId}/interact`;
  } else {
    throw new Error("Invalid target type for interaction.");
  }

  const payload: { action: string; optionIndex?: number } = { action };
  if (action === "VOTE") {
    if (optionIndex === undefined || optionIndex < 0)
      throw new Error("Option index required for VOTE.");
    payload.optionIndex = optionIndex;
  }

  try {
    const response = await fetch(url, {
      method: "POST",
      headers: {
        Authorization: `Bearer ${tokens.accessToken}`,
        "Content-Type": "application/json",
        Accept: "application/json",
      },
      body: JSON.stringify(payload),
    });

    const responseData = await response.json();
    if (!response.ok) {
      throw new Error(
        responseData.error || `Interaction failed (${response.status})`
      );
    }

    return responseData as InteractionApiResponse;
  } catch {
    throw new Error("Unknown interaction error.");
  }
}

export async function deleteThreadApi(threadId: string): Promise<void> {
  const tokens = getTokens();
  if (!tokens.accessToken) throw new Error("Unauthorized");
  if (!threadId) throw new Error("Thread ID required.");

  const url = `${API_BASE_URL}/threads/${threadId}`;

  try {
    const response = await fetch(url, {
      method: "DELETE",
      headers: { Authorization: `Bearer ${tokens.accessToken}` },
    });

    if (!response.ok) {
      if (response.status === 204) {
        return;
      }
      let errorMsg = `Failed delete (${response.status})`;
      try {
        const errData = await response.json();
        errorMsg = errData.error || errorMsg;
      } catch {
        throw new Error(errorMsg);
      }
    }
  } catch {
    throw new Error("Unknown error during delete.");
  }
}

export async function pinThreadApi(threadId: string): Promise<void> {
  const tokens = getTokens();
  if (!tokens.accessToken) throw new Error("Unauthorized");
  if (!threadId) throw new Error("Thread ID required.");
  const url = `${API_BASE_URL}/threads/${threadId}/pin`;
  try {
    const response = await fetch(url, {
      method: "POST",
      headers: { Authorization: `Bearer ${tokens.accessToken}` },
    });
    if (!response.ok && response.status !== 204) {
      throw new Error(`Failed pin (${response.status})`);
    }
  } catch {
    throw new Error("Failed to pin thread.");
  }
}

export async function unpinThreadApi(threadId: string): Promise<void> {
  const tokens = getTokens();
  if (!tokens.accessToken) throw new Error("Unauthorized");
  if (!threadId) throw new Error("Thread ID required.");
  const url = `${API_BASE_URL}/threads/${threadId}/unpin`;
  try {
    const response = await fetch(url, {
      method: "POST",
      headers: { Authorization: `Bearer ${tokens.accessToken}` },
    });
    if (!response.ok && response.status !== 204) {
      throw new Error(`Failed unpin (${response.status})`);
    }
  } catch {
    throw new Error("Failed to unpin thread.");
  }
}

export async function createReplyApi(
  parentThreadId: string,
  payload: CreateReplyPayload
): Promise<{ success: boolean; replyCount?: number }> {
  const tokens = getTokens();
  if (!tokens.accessToken) {
    throw new Error("Unauthorized: Access token required to create a reply.");
  }
  if (!parentThreadId) {
    throw new Error("Parent Thread ID is required to create a reply.");
  }

  const url = `${API_BASE_URL}/threads/${parentThreadId}/replies`;

  try {
    const response = await fetch(url, {
      method: "POST",
      headers: {
        Authorization: `Bearer ${tokens.accessToken}`,
        "Content-Type": "application/json",
        Accept: "application/json",
      },
      body: JSON.stringify(payload),
    });

    if (!response.ok) {
      const responseData = await response.json();
      throw new Error(
        responseData.error || `Failed to create reply (HTTP ${response.status})`
      );
    }

    const responseData = await response.json();
    return {
      success: responseData.success === true,
      replyCount: responseData.replyCount,
    };
  } catch {
    throw new Error("Failed to create reply.");
  }
}

export async function likeThreadApi(
  threadId: string
): Promise<InteractionApiResponse | void> {
  return interactWithTarget(threadId, "LIKE", "THREAD");
}

export async function unlikeThreadApi(
  threadId: string
): Promise<InteractionApiResponse | void> {
  return interactWithTarget(threadId, "UNLIKE", "THREAD");
}

export async function repostThreadApi(
  threadId: string
): Promise<InteractionApiResponse | void> {
  return interactWithTarget(threadId, "REPOST", "THREAD");
}

export async function unrepostThreadApi(
  threadId: string
): Promise<InteractionApiResponse | void> {
  return interactWithTarget(threadId, "UNREPOST", "THREAD");
}

export async function bookmarkThreadApi(
  threadId: string
): Promise<InteractionApiResponse | void> {
  return interactWithTarget(threadId, "BOOKMARK", "THREAD");
}

export async function unbookmarkThreadApi(
  threadId: string
): Promise<InteractionApiResponse | void> {
  return interactWithTarget(threadId, "UNBOOKMARK", "THREAD");
}

function mapApiThreadToThreadData(threadData: ApiThreadData): ThreadData {
  if (!threadData || typeof threadData !== "object" || !threadData.id) {
    throw new Error("Invalid thread data structure");
  }

  const authorData = threadData.author;
  const communityData = threadData.community;
  const pollData = threadData.poll;
  const reposterData = threadData.reposter;
  const originalThreadData = threadData.originalThread;

  return {
    id: threadData.id,
    content: threadData.content || "",
    mediaUrls: Array.isArray(threadData.mediaUrls) ? threadData.mediaUrls : [],
    author: {
      id: authorData.id,
      name: authorData.name,
      username: authorData.username,
      profilePicture: authorData.profilePicture || "/default-avatar.png",
      isVerified: authorData.isVerified || false,
    },
    createdAt: threadData.createdAt,
    publishedAt: threadData.publishedAt || threadData.createdAt,
    replySetting: threadData.replySetting || "EVERYONE",
    categories: Array.isArray(threadData.categories)
      ? threadData.categories.map((cat) => ({
          id: cat.id,
          name: cat.name,
        }))
      : [],
    likeCount: threadData.likeCount ?? 0,
    replyCount: threadData.replyCount ?? 0,
    repostCount: threadData.repostCount ?? 0,
    bookmarkCount: threadData.bookmarkCount ?? 0,
    isLiked: threadData.isLiked || false,
    isBookmarked: threadData.isBookmarked || false,
    isReposted: threadData.isReposted || false,
    hasReplied: threadData.hasReplied || false,
    isPinned: threadData.isPinned || false,
    isAdvertisement: threadData.isAdvertisement || false,
    poll: pollData
      ? {
          id: pollData.id,
          question: pollData.question,
          options: pollData.options.map((opt) => ({
            option: opt.text,
            votes: opt.votes,
            isVotedByUser: false,
          })),
          status: pollData.status,
          expiresAt: pollData.expiresAt || "",
          totalVotes: pollData.totalVotes || 0,
          userVotedOptionIndex: pollData.userVotedOptionIndex,
        }
      : undefined,
    community: communityData
      ? {
          id: communityData.id,
          name: communityData.name,
        }
      : undefined,
    reposter: reposterData
      ? {
          id: reposterData.id,
          name: reposterData.name,
          username: reposterData.username,
          profilePicture: reposterData.profilePicture || "/default-avatar.png",
          isVerified: reposterData.isVerified || false,
        }
      : undefined,
    originalThread: originalThreadData
      ? mapApiThreadToThreadData(originalThreadData)
      : undefined,
    parentThreadId: threadData.parentThreadId,
  };
}

export async function fetchUserThreads(username: string, page = 1, limit = 20) {
  try {
    const tokens = getTokens();
    const accessToken = tokens?.accessToken;

    const response = await fetch(
      `${API_BASE_URL}/threads/user/${username}?page=${page}&limit=${limit}`,
      {
        method: "GET",
        headers: {
          "Content-Type": "application/json",
          Authorization: accessToken ? `Bearer ${accessToken}` : "",
        },
      }
    );
    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.message || "Failed to fetch user threads");
    }

    const result = {
      status: "success",
      data: {
        threads: data.data.threads || [],
        hasMore: data.data.hasMore || false,
        total: data.data.total || 0,
      },
    };

    return result;
  } catch (error) {
    return {
      status: "error",
      error:
        error instanceof Error ? error.message : "Failed to fetch user threads",
    };
  }
}

export async function fetchUserReplies(username: string, page = 1, limit = 20) {
  try {
    const tokens = getTokens();
    const accessToken = tokens?.accessToken;

    const response = await fetch(
      `${API_BASE_URL}/threads/replies/user/${username}?page=${page}&limit=${limit}`,
      {
        method: "GET",
        headers: {
          "Content-Type": "application/json",
          Authorization: accessToken ? `Bearer ${accessToken}` : "",
        },
      }
    );

    const data = await response.json();
    if (!response.ok) {
      throw new Error(data.message || "Failed to fetch user replies");
    }
    return {
      status: "success",
      data: {
        threads: data.data.threads || [],
        hasMore: data.data.hasMore || false,
        total: data.data.total || 0,
      },
    };
  } catch (error) {
    return {
      status: "error",
      error:
        error instanceof Error ? error.message : "Failed to fetch user replies",
    };
  }
}

export async function fetchUserLikes(username: string, page = 1, limit = 20) {
  try {
    const tokens = getTokens();
    const accessToken = tokens?.accessToken;

    const response = await fetch(
      `${API_BASE_URL}/threads/likes/user/${username}?page=${page}&limit=${limit}`,
      {
        method: "GET",
        headers: {
          "Content-Type": "application/json",
          Authorization: accessToken ? `Bearer ${accessToken}` : "",
        },
      }
    );

    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.message || "Failed to fetch user likes");
    }
    return {
      status: "success",
      data: {
        threads: data.data?.threads || [],
        hasMore: data.data?.hasMore || false,
        total: data.data?.total || 0,
      },
    };
  } catch (error) {
    return {
      status: "error",
      error:
        error instanceof Error ? error.message : "Failed to fetch user likes",
    };
  }
}

export async function fetchUserMedia(username: string, page = 1, limit = 20) {
  try {
    const tokens = getTokens();
    const accessToken = tokens?.accessToken;

    const response = await fetch(
      `${API_BASE_URL}/threads/media/user/${username}?page=${page}&limit=${limit}`,
      {
        method: "GET",
        headers: {
          "Content-Type": "application/json",
          Authorization: accessToken ? `Bearer ${accessToken}` : "",
        },
      }
    );

    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.message || "Failed to fetch user media");
    }
    const mediaItems = (data.data?.threads || []).flatMap(
      (thread: ApiThreadData) => {
        if (
          !thread.mediaUrls ||
          !Array.isArray(thread.mediaUrls) ||
          thread.mediaUrls.length === 0
        ) {
          return [];
        }

        return thread.mediaUrls.map((mediaUrl: string) => {
          const mediaItem = {
            id: `${thread.id}-${mediaUrl.substring(
              mediaUrl.lastIndexOf("/") + 1
            )}`,
            threadId: thread.id,
            mediaUrl: mediaUrl,
            threadContent: thread.content,
            createdAt: thread.createdAt,
            author: thread.author,
          };

          return mediaItem;
        });
      }
    );

    return {
      status: "success",
      data: {
        media: mediaItems,
        hasMore: data.data?.hasMore || false,
        total: data.data?.total || 0,
      },
    };
  } catch (error) {
    return {
      status: "error",
      error:
        error instanceof Error ? error.message : "Failed to fetch user media",
    };
  }
}

export async function pinThread(threadId: string) {
  try {
    const tokens = getTokens();
    const accessToken = tokens?.accessToken;

    const response = await fetch(`${API_BASE_URL}/threads/${threadId}/pin`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Authorization: accessToken ? `Bearer ${accessToken}` : "",
      },
    });

    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.message || "Failed to pin thread");
    }

    return {
      status: "success",
      data: data,
    };
  } catch (error) {
    return {
      status: "error",
      error: error instanceof Error ? error.message : "Failed to pin thread",
    };
  }
}

export async function unpinThread(threadId: string) {
  try {
    const tokens = getTokens();
    const accessToken = tokens?.accessToken;

    const response = await fetch(`${API_BASE_URL}/threads/${threadId}/unpin`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Authorization: accessToken ? `Bearer ${accessToken}` : "",
      },
    });

    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.message || "Failed to unpin thread");
    }

    return {
      status: "success",
      data: data,
    };
  } catch (error) {
    return {
      status: "error",
      error: error instanceof Error ? error.message : "Failed to unpin thread",
    };
  }
}

export async function createThread(threadData: CreateThreadData) {
  try {
    const tokens = getTokens();
    const accessToken = tokens?.accessToken;

    const response = await fetch(`${API_BASE_URL}/threads`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Authorization: accessToken ? `Bearer ${accessToken}` : "",
      },
      body: JSON.stringify(threadData),
    });

    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.message || "Failed to create thread");
    }

    return {
      status: "success",
      data: data,
    };
  } catch (error) {
    return {
      status: "error",
      error: error instanceof Error ? error.message : "Failed to create thread",
    };
  }
}

export async function deleteThread(threadId: string) {
  try {
    const tokens = getTokens();
    const accessToken = tokens?.accessToken;

    const response = await fetch(`${API_BASE_URL}/threads/${threadId}`, {
      method: "DELETE",
      headers: {
        "Content-Type": "application/json",
        Authorization: accessToken ? `Bearer ${accessToken}` : "",
      },
    });

    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.message || "Failed to delete thread");
    }

    return {
      status: "success",
      data: data,
    };
  } catch (error) {
    return {
      status: "error",
      error: error instanceof Error ? error.message : "Failed to delete thread",
    };
  }
}

export async function likeThread(threadId: string) {
  try {
    const tokens = getTokens();
    const accessToken = tokens?.accessToken;

    const response = await fetch(`${API_BASE_URL}/threads/${threadId}/like`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Authorization: accessToken ? `Bearer ${accessToken}` : "",
      },
    });

    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.message || "Failed to like thread");
    }

    return {
      status: "success",
      data: data,
    };
  } catch (error) {
    return {
      status: "error",
      error: error instanceof Error ? error.message : "Failed to like thread",
    };
  }
}

export async function unlikeThread(threadId: string) {
  try {
    const tokens = getTokens();
    const accessToken = tokens?.accessToken;

    const response = await fetch(`${API_BASE_URL}/threads/${threadId}/unlike`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Authorization: accessToken ? `Bearer ${accessToken}` : "",
      },
    });

    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.message || "Failed to unlike thread");
    }

    return {
      status: "success",
      data: data,
    };
  } catch (error) {
    return {
      status: "error",
      error: error instanceof Error ? error.message : "Failed to unlike thread",
    };
  }
}

export async function repostThread(threadId: string) {
  try {
    const token = getTokens();

    const response = await fetch(`${API_BASE_URL}/threads/${threadId}/repost`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Authorization: token ? `Bearer ${token}` : "",
      },
    });

    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.message || "Failed to repost thread");
    }

    return {
      status: "success",
      data: data,
    };
  } catch (error) {
    return {
      status: "error",
      error: error instanceof Error ? error.message : "Failed to repost thread",
    };
  }
}

export async function unrepostThread(threadId: string) {
  try {
    const token = getTokens();

    const response = await fetch(
      `${API_BASE_URL}/threads/${threadId}/unrepost`,
      {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: token ? `Bearer ${token}` : "",
        },
      }
    );

    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.message || "Failed to unrepost thread");
    }

    return {
      status: "success",
      data: data,
    };
  } catch (error) {
    return {
      status: "error",
      error:
        error instanceof Error ? error.message : "Failed to unrepost thread",
    };
  }
}

export async function fetchTrendingHashtags(limit = 10) {
  try {
    const tokens = getTokens();
    const accessToken = tokens?.accessToken;

    const apiUrl = `${API_BASE_URL}/threads/trending-hashtags?limit=${limit}`;

    const response = await fetch(apiUrl, {
      method: "GET",
      headers: {
        "Content-Type": "application/json",
        Authorization: accessToken ? `Bearer ${accessToken}` : "",
      },
    });

    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.message || "Failed to fetch trending hashtags");
    }
    const result = {
      status: "success",
      data: data.data || [],
    };

    return result;
  } catch (error) {
    const errorResult = {
      status: "error",
      error:
        error instanceof Error
          ? error.message
          : "Failed to fetch trending hashtags",
      data: [],
    };

    return errorResult;
  }
}

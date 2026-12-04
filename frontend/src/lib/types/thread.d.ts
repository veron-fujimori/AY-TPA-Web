export interface ThreadAuthor {
  id: string;
  name: string;
  username: string;
  profilePicture: string;
  isVerified?: boolean;
}

export interface ThreadCommunity {
  id: string;
  name: string;
}

export interface ThreadCategory {
  id: string;
  name: string;
}

export interface ThreadPollOption {
  option: string;
  votes: number;
  isVotedByUser?: boolean;
}

export interface ThreadPoll {
  id: string;
  question: string;
  options: ThreadPollOption[];
  status: "ACTIVE" | "CLOSED";
  expiresAt: string;
  totalVotes: number;
  userVotedOptionIndex?: number;
}

export interface ThreadData {
  id: string;
  content: string;
  mediaUrls: string[];
  author: ThreadAuthor;
  createdAt: string;
  publishedAt: string;
  categories: ThreadCategory[];
  replySetting: "EVERYONE" | "ACCOUNTS_YOU_FOLLOW" | "VERIFIED_ACCOUNTS";
  likeCount: number;
  replyCount: number;
  repostCount: number;
  bookmarkCount: number;
  isLiked: boolean;
  isBookmarked: boolean;
  isReposted: boolean;
  hasReplied?: boolean;
  isAdvertisement?: boolean;

  poll?: ThreadPoll;
  community?: ThreadCommunity;
  isPinned?: boolean;
  isPinnedByAuthor?: boolean;

  isRepostType?: boolean;
  reposter?: ThreadAuthor;
  originalThread?:
    | Partial<ThreadData>
    | {
        id: string;
        author: ThreadAuthor;
        content?: string;
        createdAt?: string;
      };
  parentThreadId?: string;
  parentThreadAuthor?: {
    username: string;
    name?: string;
    id?: string;
  };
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

export interface CreateThreadPayload {
  content: string;
  mediaUrls?: string[];
  replySetting: "EVERYONE" | "ACCOUNTS_YOU_FOLLOW" | "VERIFIED_ACCOUNTS";
  categoryIds?: string[];
  poll?: { question: string; options: string[]; durationMinutes: number };
  scheduledAt?: string | null;
  communityId?: string | null;
}

export interface ReplyAuthor {
  id: string;
  name: string;
  username: string;
  profilePicture: string;
  isVerified?: boolean;
}

export interface ReplyData {
  id: string;
  content: string;
  author: ReplyAuthor;
  createdAt: string;
  mediaUrls?: string[];
  likeCount: number;
  replyCount: number;
  repostCount: number;
  isLiked: boolean;
  isReposted: boolean;
  isBookmarked: boolean;
  hasReplied: boolean;
}

import { getTokens } from "@/lib/utils/auth";

export async function fetchBookmarkedThreads(
  page = 1,
  pageSize = 10
): Promise<any> {
  const tokens = getTokens();
  if (!tokens.accessToken) {
    throw new Error("Unauthorized. Please login.");
  }

  const apiUrl = import.meta.env.VITE_API_BASE_URL || "http://localhost:8000";

  const response = await fetch(
    `${apiUrl}/user/bookmarks?page=${page}&pageSize=${pageSize}`,
    {
      method: "GET",
      headers: {
        Authorization: `Bearer ${tokens.accessToken}`,
        "Content-Type": "application/json",
      },
    }
  );


  if (!response.ok) {
    const errorData = await response.json();
    throw new Error(errorData.error || "Failed to fetch bookmarked threads");
  }
  const data = await response.json();
  return data;
}

export async function bookmarkThread(threadId: string): Promise<any> {
  const tokens = getTokens();
  if (!tokens.accessToken) {
    throw new Error("Unauthorized. Please login.");
  }

  const apiUrl = import.meta.env.VITE_API_BASE_URL || "http://localhost:8000";
  const response = await fetch(`${apiUrl}/threads/${threadId}/bookmark`, {
    method: "POST",
    headers: {
      Authorization: `Bearer ${tokens.accessToken}`,
      "Content-Type": "application/json",
    },
  });

  if (!response.ok) {
    const errorData = await response.json();
    throw new Error(errorData.error || "Failed to bookmark thread");
  }

  const data = await response.json();
  return data;
}


export async function unbookmarkThread(threadId: string): Promise<any> {
  const tokens = getTokens();
  if (!tokens.accessToken) {
    throw new Error("Unauthorized. Please login.");
  }

  const apiUrl = import.meta.env.VITE_API_BASE_URL || "http://localhost:8000";
  const response = await fetch(`${apiUrl}/threads/${threadId}/bookmark`, {
    method: "DELETE",
    headers: {
      Authorization: `Bearer ${tokens.accessToken}`,
      "Content-Type": "application/json",
    },
  });

  if (!response.ok) {
    const errorData = await response.json();
    throw new Error(errorData.error || "Failed to unbookmark thread");
  }

  const data = await response.json();
  return data;
}

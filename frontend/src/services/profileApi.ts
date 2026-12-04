import { getTokens } from "@/lib/utils/auth";
const API_BASE_URL =
  import.meta.env.VITE_API_BASE_URL || "http://localhost:8000";

export async function fetchUserProfile(username: string) {
  try {
    if (!username || username === "undefined") {
      return {
        status: "error",
        error: "Invalid username parameter",
      };
    }

    const tokens = getTokens();

    const accessToken = tokens?.accessToken;

    if (!accessToken) {
      return {
        status: "error",
        error: "Authentication required to view profiles",
      };
    }

    const response = await fetch(`${API_BASE_URL}/users/profile/${username}`, {
      method: "GET",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${accessToken}`,
      },
    });

    const data = await response.json();

    if (!response.ok) {
      return {
        status: "error",
        error: data.error || "Failed to fetch profile",
      };
    }

    const profileData = data.data?.data?.profile || data.data?.profile || data;

    const result = {
      status: "success",
      ...profileData,
    };


    return result;
  } catch (error) {

    return {
      status: "error",
      error: error.message || "An unexpected error occurred",
    };
  }
}
/**
 * Update user profile
 * @param userData - Updated profile data
 * @returns Updated profile data
 */
export async function updateUserProfile(userData: any) {
  try {
    const tokens = getTokens();
    const accessToken = tokens?.accessToken;

    if (!accessToken) {
      return {
        status: "error",
        error: "Authentication required",
      };
    }



    const response = await fetch(`${API_BASE_URL}/users/profile`, {
      method: "PUT",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${accessToken}`,
      },
      body: JSON.stringify(userData),
    });

    const data = await response.json();


    if (!response.ok) {
      throw new Error(data.message || "Failed to update profile");
    }

    const profileData = data.data?.data?.profile || data.data?.profile || data;

    return {
      status: "success",
      ...profileData,
    };
  } catch (error) {

    return {
      status: "error",
      error: error.message || "Failed to update profile",
    };
  }
}

/**
 * Follow a user
 * @param username - Username of the user to follow
 * @returns Follow status
 */
export async function followUser(username: string) {
  try {
    const tokens = getTokens();
    const accessToken = tokens?.accessToken;

    const response = await fetch(
      `${API_BASE_URL}/users/profile/follow/${username}`,
      {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: accessToken ? `Bearer ${accessToken}` : "",
        },
      }
    );

    const data = await response.json();
    if (!response.ok) {
      throw new Error(data.message || "Failed to follow user");
    }

    return {
      status: "success",
      data: data,
    };
  } catch (error) {

    return {
      status: "error",
      error: error.message || "Failed to follow user",
    };
  }
}

/**
 * Unfollow a user
 * @param username - Username of the user to unfollow
 * @returns Unfollow status
 */
export async function unfollowUser(username: string) {
  try {
    const tokens = getTokens();
    const accessToken = tokens?.accessToken;

    const response = await fetch(
      `${API_BASE_URL}/users/profile/unfollow/${username}`,
      {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: accessToken ? `Bearer ${accessToken}` : "",
        },
      }
    );

    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.message || "Failed to unfollow user");
    }

    return {
      status: "success",
      data: data,
    };
  } catch (error) {

    return {
      status: "error",
      error: error.message || "Failed to unfollow user",
    };
  }
}

/**
 * Fetch user followers
 * @param username - Username to fetch followers for
 * @param page - Page number for pagination
 * @param limit - Number of followers per page
 * @returns List of followers
 */
export async function fetchUserFollowers(
  username: string,
  page = 1,
  limit = 20
) {
  try {
    const tokens = getTokens();
    const accessToken = tokens?.accessToken;

    const response = await fetch(
      `${API_BASE_URL}/users/${username}/followers?page=${page}&limit=${limit}`,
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
      throw new Error(data.message || "Failed to fetch followers");
    }

    return {
      status: "success",
      data: data,
    };
  } catch (error) {

    return {
      status: "error",
      error: error.message || "Failed to fetch followers",
    };
  }
}

/**
 * Fetch users that a user is following
 * @param username - Username to fetch following for
 * @param page - Page number for pagination
 * @param limit - Number of following per page
 * @returns List of following
 */
export async function fetchUserFollowing(
  username: string,
  page = 1,
  limit = 20
) {
  try {
    const token = getTokens();

    const response = await fetch(
      `${API_BASE_URL}/users/${username}/following?page=${page}&limit=${limit}`,
      {
        method: "GET",
        headers: {
          "Content-Type": "application/json",
          Authorization: token ? `Bearer ${token}` : "",
        },
      }
    );

    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.message || "Failed to fetch following");
    }

    return {
      status: "success",
      data: data,
    };
  } catch (error) {

    return {
      status: "error",
      error: error.message || "Failed to fetch following",
    };
  }
}

/**
 * Get suggested users to follow
 * @param limit - Number of suggestions to return
 * @returns List of suggested users
 */
export async function getSuggestedUsers(limit = 5) {
  try {
    const token = getTokens();

    const response = await fetch(
      `${API_BASE_URL}/users/suggestions?limit=${limit}`,
      {
        method: "GET",
        headers: {
          "Content-Type": "application/json",
          Authorization: token ? `Bearer ${token}` : "",
        },
      }
    );

    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.message || "Failed to fetch suggestions");
    }

    return {
      status: "success",
      data: data,
    };
  } catch (error) {

    return {
      status: "error",
      error: error.message || "Failed to fetch suggestions",
    };
  }
}

/**
 * Search for users
 * @param query - Search query
 * @param page - Page number for pagination
 * @param limit - Number of results per page
 * @returns List of matching users
 */
export async function searchUsers(query: string, page = 1, limit = 20) {





  try {
    const tokens = getTokens();
    const accessToken = tokens?.accessToken;



    if (!accessToken) {
      return {
        status: "error",
        error: "Authentication required",
      };
    }

    const apiUrl = `${API_BASE_URL}/users/search?query=${query}&page=${page}&limit=${limit}`;


    const response = await fetch(apiUrl, {
      method: "GET",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${accessToken}`,
      },
    });




    const data = await response.json();



    if (!response.ok) {
      throw new Error(data.message || "Failed to search users");
    }


    return {
      status: "success",
      data: data,
    };
  } catch (error) {


    return {
      status: "error",
      error: error.message || "Failed to search users",
    };
  }
}

/**
 * Check if a username is available
 * @param username - Username to check
 * @returns Availability status
 */
export async function checkUsernameAvailability(username: string) {
  try {
    const response = await fetch(
      `${API_BASE_URL}/users/check-username/${username}`,
      {
        method: "GET",
        headers: {
          "Content-Type": "application/json",
        },
      }
    );

    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.message || "Failed to check username");
    }

    return {
      status: "success",
      data: data,
    };
  } catch (error) {

    return {
      status: "error",
      error: error.message || "Failed to check username",
    };
  }
}

/**
 * Block a user
 * @param username - Username of the user to block
 * @returns Block status
 */
export async function blockUser(username: string) {
  try {
    const tokens = getTokens();
    const accessToken = tokens?.accessToken;

    if (!accessToken) {
      return {
        status: "error",
        error: "Authentication required",
      };
    }

    const response = await fetch(
      `${API_BASE_URL}/users/profile/block/${username}`,
      {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${accessToken}`,
        },
      }
    );

    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.message || "Failed to block user");
    }

    return {
      status: "success",
      data: data,
    };
  } catch (error) {

    return {
      status: "error",
      error: error.message || "Failed to block user",
    };
  }
}

/**
 * Report a user
 * @param username - Username of the user to report
 * @param reason - Reason for reporting the user
 * @returns Report status
 */
export async function reportUser(username: string, reason: string) {
  try {
    const tokens = getTokens();
    const accessToken = tokens?.accessToken;

    if (!accessToken) {
      return {
        status: "error",
        error: "Authentication required",
      };
    }

    const response = await fetch(
      `${API_BASE_URL}/users/profile/report/${username}`,
      {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${accessToken}`,
        },
        body: JSON.stringify({ reason }),
      }
    );

    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.message || "Failed to report user");
    }

    return {
      status: "success",
      data: data,
    };
  } catch (error) {

    return {
      status: "error",
      error: error.message || "Failed to report user",
    };
  }
}

/**
 * Fetch top users with most followers
 * @param limit - Number of top users to return
 * @returns List of top users
 */
export async function fetchTopUsers(limit = 3) {

  try {
    const tokens = getTokens();

    const accessToken = tokens?.accessToken;
    if (!accessToken) {

      return {
        status: "error",
        error: "Authentication required",
        data: [],
      };
    }

    const apiUrl = `${API_BASE_URL}/user/top-follower?limit=${limit}`;


    const response = await fetch(apiUrl, {
      method: "GET",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${accessToken}`,
      },
    });


    const data = await response.json();



    if (!response.ok) {
      throw new Error(data.message || "Failed to fetch top users");
    }
    const mappedUsers = (data.data?.users || []).map((user) => ({
      id: user.id,
      name: user.name,
      username: user.username,
      profilePicture: user.profile_picture || user.profilePicture,
      isVerified:
        user.is_verified !== undefined ? user.is_verified : user.isVerified,
      followerCount:
        user.follower_count !== undefined
          ? user.follower_count
          : user.followerCount,
    }));

    const result = {
      status: "success",
      data: mappedUsers,
    };

    return result;
  } catch (error) {

    return {
      status: "error",
      error:
        error instanceof Error ? error.message : "Failed to fetch top users",
      data: [],
    };
  }
}

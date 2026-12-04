import axios from "axios";
import { getTokens } from "@/lib/utils/auth";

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


export interface Chat {
  id: string;
  name: string;
  is_group: boolean;
  created_at: string;
  updated_at: string;
  created_by?: string;
  participants: Participant[];
  last_message?: Message;
}

export interface Participant {
  id: string;
  user_id: string;
  chat_id: string;
  created_at: string;
  username?: string;
  avatar_url?: string;
  profile_picture?: string;
}

export interface Message {
  id: string;
  chat_id: string;
  sender_id: string;
  content: string;
  type: string;
  media_url?: string;
  created_at: string;
  updated_at: string;
  sender_name?: string;
  sender_avatar?: string;
  sender_profile_picture?: string;
  is_unsent?: boolean;
  sender?: {
    name?: string;
    profile_picture?: string;
  };
  chat_name?: string;
}

export interface CreateChatRequest {
  name: string;
  is_group: boolean;
  participants: string[];
}

export interface SendMessageRequest {
  chat_id: string;
  content: string;
  type: "text" | "image" | "video" | "gif";
  media_url?: string;
}

export async function createChat(data: CreateChatRequest) {
  try {
    const response = await api.post("/chat", data);
    return { status: "success", data: response.data };
  } catch (error) {
    if (axios.isAxiosError(error)) {
      return {
        status: "error",
        error: `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`,
      };
    }
    return {
      status: "error",
      error: error instanceof Error ? error.message : "Unknown error",
    };
  }
}

export async function getChats(page = 1, limit = 20) {
  try {
    const response = await api.get("/chat?page=" + page + "&limit=" + limit);
    return { status: "success", data: response.data };
  } catch (error) {
    if (axios.isAxiosError(error)) {
      return {
        status: "error",
        error: `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`,
      };
    }
    return {
      status: "error",
      error: error instanceof Error ? error.message : "Unknown error",
    };
  }
}

export async function getChatDetails(chatId: string) {
  try {
    const response = await api.get("/chat/" + chatId);
    return { status: "success", data: response.data };
  } catch (error) {
    if (axios.isAxiosError(error)) {
      return {
        status: "error",
        error: `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`,
      };
    }
    return {
      status: "error",
      error: error instanceof Error ? error.message : "Unknown error",
    };
  }
}

export async function deleteChat(chatId: string) {
  try {
    const response = await api.delete("/chat/" + chatId);
    return { status: "success", data: response.data };
  } catch (error) {
    if (axios.isAxiosError(error)) {
      return {
        status: "error",
        error: `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`,
      };
    }
    return {
      status: "error",
      error: error instanceof Error ? error.message : "Unknown error",
    };
  }
}

export async function getMessages(chatId: string, page = 1, limit = 50) {
  try {
    const response = await api.get(
      `/chat/${chatId}/messages?page=${page}&limit=${limit}`
    );
    return { status: "success", data: response.data };
  } catch (error) {
    if (axios.isAxiosError(error)) {
      return {
        status: "error",
        error: `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`,
      };
    }
    return {
      status: "error",
      error: error instanceof Error ? error.message : "Unknown error",
    };
  }
}

export async function sendMessage(data: SendMessageRequest) {
  try {
    const response = await api.post(`/chat/${data.chat_id}/send`, data);
    return { status: "success", data: response.data };
  } catch (error) {
    if (axios.isAxiosError(error)) {
      return {
        status: "error",
        error: `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`,
      };
    }
    return {
      status: "error",
      error: error instanceof Error ? error.message : "Unknown error",
    };
  }
}

export async function unsendMessage(messageId: string) {
  try {
    const response = await api.delete(`/chat/messages/${messageId}/unsend`);
    return { status: "success", data: response.data };
  } catch (error) {
    if (axios.isAxiosError(error)) {
      return {
        status: "error",
        error: `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`,
      };
    }
    return {
      status: "error",
      error: error instanceof Error ? error.message : "Unknown error",
    };
  }
}

export async function addParticipant(chatId: string, participantId: string) {
  try {
    const response = await api.post(`/chat/${chatId}/participants`, {
      participant_id: participantId,
    });
    return { status: "success", data: response.data };
  } catch (error) {
    if (axios.isAxiosError(error)) {
      return {
        status: "error",
        error: `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`,
      };
    }
    return {
      status: "error",
      error: error instanceof Error ? error.message : "Unknown error",
    };
  }
}

export async function removeParticipant(chatId: string, participantId: string) {
  try {
    const response = await api.delete(
      `/chat/${chatId}/participants/${participantId}`
    );
    return { status: "success", data: response.data };
  } catch (error) {
    if (axios.isAxiosError(error)) {
      return {
        status: "error",
        error: `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`,
      };
    }
    return {
      status: "error",
      error: error instanceof Error ? error.message : "Unknown error",
    };
  }
}

export async function searchMessages(
  query: string,
  chatId?: string,
  page = 1,
  limit = 20
) {
  try {
    let url = `/chat/search?q=${encodeURIComponent(
      query
    )}&page=${page}&limit=${limit}`;
    if (chatId) {
      url += `&chat_id=${chatId}`;
    }
    const response = await api.get(url);
    return { status: "success", data: response.data };
  } catch (error) {
    if (axios.isAxiosError(error)) {
      return {
        status: "error",
        error: `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`,
      };
    }
    return {
      status: "error",
      error: error instanceof Error ? error.message : "Unknown error",
    };
  }
}

export async function testChatApi() {
  try {
    const tokens = getTokens();

    if (!tokens?.accessToken) {
      return { status: "error", error: "Authentication required" };
    }


    const response = await api.get("/chat?page=1&limit=10");
    return { status: "success", data: response.data };
  } catch (error) {
    if (axios.isAxiosError(error)) {
      return {
        status: "error",
        error: `API Error (${error.response?.status}): ${
          error.response?.data?.message || error.message
        }`,
      };
    }
    return {
      status: "error",
      error: error instanceof Error ? error.message : "Unknown error",
    };
  }
}

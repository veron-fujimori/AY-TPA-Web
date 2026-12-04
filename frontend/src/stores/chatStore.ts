import { writable, derived } from "svelte/store";
import * as chatApi from "@/services/chatApi";
import type { Conversation, Message } from "@/services/chatApi";

interface ChatStore {
  conversations: Conversation[];
  messages: Record<string, Message[]>;
  activeConversationId: string | null;
  hasMoreMessages: Record<string, boolean>;
  searchResults: {
    conversations: Conversation[];
    messages: Message[];
  } | null;
  isLoading: boolean;
  error: string | null;
  websocket: WebSocket | null;
}

interface WebSocketBaseMessage {
  type: string;
}

interface NewMessageEvent extends WebSocketBaseMessage {
  type: "new_message";
  message: Message;
}

interface MessageDeletedEvent extends WebSocketBaseMessage {
  type: "message_deleted";
  message_id: string;
  conversation_id: string;
}

interface ConversationUpdatedEvent extends WebSocketBaseMessage {
  type: "conversation_updated";
  conversation_id: string;
}

interface ConversationDeletedEvent extends WebSocketBaseMessage {
  type: "conversation_deleted";
  conversation_id: string;
}

type WebSocketMessage =
  | NewMessageEvent
  | MessageDeletedEvent
  | ConversationUpdatedEvent
  | ConversationDeletedEvent;

const initialState: ChatStore = {
  conversations: [],
  messages: {},
  activeConversationId: null,
  hasMoreMessages: {},
  searchResults: null,
  isLoading: false,
  error: null,
  websocket: null,
};

const store = writable<ChatStore>(initialState);

export const activeConversation = derived(store, ($store) =>
  $store.activeConversationId
    ? $store.conversations.find((c) => c.id === $store.activeConversationId) ||
      null
    : null
);

export const activeMessages = derived(store, ($store) => {
  if (!$store.activeConversationId) return [];
  return $store.messages[$store.activeConversationId] || [];
});

export const chatStore = {
  subscribe: store.subscribe,

  async loadConversations() {
    store.update((state) => ({ ...state, isLoading: true, error: null }));

    try {
      const data = await chatApi.getConversations();

      store.update((state) => ({
        ...state,
        conversations: data.conversations,
        isLoading: false,
      }));
    } catch (error) {

      store.update((state) => ({
        ...state,
        isLoading: false,
        error: error instanceof Error ? error.message : "Failed to load conversations",
      }));
    }
  },

  async loadConversation(conversationId: string) {
    store.update((state) => ({ ...state, isLoading: true, error: null }));

    try {
      const conversation = await chatApi.getConversation(conversationId);

      store.update((state) => {
        const conversations = state.conversations.find(
          (c) => c.id === conversationId
        )
          ? state.conversations.map((c) =>
              c.id === conversationId ? conversation : c
            )
          : [...state.conversations, conversation];

        return {
          ...state,
          conversations,
          isLoading: false,
        };
      });
    } catch (error) {

      store.update((state) => ({
        ...state,
        isLoading: false,
        error: error instanceof Error ? error.message : "Failed to load conversation",
      }));
    }
  },

  async createConversation(
    type: number,
    name: string,
    participantIds: string[]
  ) {
    store.update((state) => ({ ...state, isLoading: true, error: null }));

    try {
      const conversation = await chatApi.createConversation(
        type,
        name,
        participantIds
      );

      store.update((state) => ({
        ...state,
        conversations: [...state.conversations, conversation],
        activeConversationId: conversation.id,
        isLoading: false,
      }));

      return conversation.id;
    } catch (error) {

      store.update((state) => ({
        ...state,
        isLoading: false,
        error:
          error instanceof Error
            ? error.message
            : "Failed to create conversation",
      }));
      throw error;
    }
  },

  async deleteConversation(conversationId: string) {
    store.update((state) => ({ ...state, isLoading: true, error: null }));

    try {
      await chatApi.deleteConversation(conversationId);

      store.update((state) => {
        const newActiveId =
          state.activeConversationId === conversationId
            ? null
            : state.activeConversationId;

        const conversations = state.conversations.filter(
          (c) => c.id !== conversationId
        );

        const { [conversationId]: _, ...messages } = state.messages;

        return {
          ...state,
          conversations,
          messages,
          activeConversationId: newActiveId,
          isLoading: false,
        };
      });
    } catch (error) {

      store.update((state) => ({
        ...state,
        isLoading: false,
        error: error instanceof Error ? error.message : "Failed to delete conversation",
      }));
      throw error;
    }
  },

  async loadMessages(conversationId: string, beforeMessageId?: string) {
    store.update((state) => ({ ...state, isLoading: true, error: null }));

    try {
      const data = await chatApi.getMessages(
        conversationId,
        50,
        beforeMessageId
      );

      store.update((state) => {
        const existingMessages = state.messages[conversationId] || [];

        const mergedMessages = beforeMessageId
          ? [
              ...data.messages,
              ...existingMessages.filter(
                (msg) => !data.messages.some((m) => m.id === msg.id)
              ),
            ]
          : data.messages;

        return {
          ...state,
          messages: {
            ...state.messages,
            [conversationId]: mergedMessages,
          },
          hasMoreMessages: {
            ...state.hasMoreMessages,
            [conversationId]: data.has_more,
          },
          isLoading: false,
        };
      });
    } catch (error) {

      store.update((state) => ({
        ...state,
        isLoading: false,
        error: error instanceof Error ? error.message : "Failed to load messages",
      }));
    }
  },

  async sendMessage(
    conversationId: string,
    content: string,
    attachments?: File[]
  ) {
    try {
      const message = await chatApi.sendMessage(
        conversationId,
        content,
        attachments
      );

      store.update((state) => {
        const existingMessages = state.messages[conversationId] || [];

        const conversations = state.conversations.map((c) => {
          if (c.id === conversationId) {
            return {
              ...c,
              last_message_preview: content || "Attachment",
              last_message_time: message.created_at,
            };
          }
          return c;
        });

        return {
          ...state,
          messages: {
            ...state.messages,
            [conversationId]: [...existingMessages, message],
          },
          conversations,
        };
      });

      return message;
    } catch (error) {

      throw error;
    }
  },

  async unsendMessage(messageId: string, conversationId: string) {
    try {
      await chatApi.unsendMessage(messageId);

      store.update((state) => {
        const messages = state.messages[conversationId] || [];
        const updatedMessages = messages.map((msg) => {
          if (msg.id === messageId) {
            return { ...msg, is_deleted: true, content: "" };
          }
          return msg;
        });

        return {
          ...state,
          messages: {
            ...state.messages,
            [conversationId]: updatedMessages,
          },
        };
      });
    } catch (error) {

      throw error;
    }
  },

  async addMembers(conversationId: string, userIds: string[]) {
    try {
      const result = await chatApi.addMembers(conversationId, userIds);

      if (result.success) {
        this.loadConversation(conversationId);
      }

      return result;
    } catch (error) {

      return {
        success: false,
        message: error instanceof Error ? error.message : "Failed to add members",
      };
    }
  },

  async removeMembers(conversationId: string, userIds: string[]) {
    try {
      const result = await chatApi.removeMembers(conversationId, userIds);

      if (result.success) {
        this.loadConversation(conversationId);
      }

      return result;
    } catch (error) {

      return {
        success: false,
        error: error instanceof Error ? error.message : "Failed to remove members",
      };
    }
  },

  async searchChat(query: string) {
    if (!query.trim()) {
      store.update((state) => ({ ...state, searchResults: null }));
      return;
    }

    store.update((state) => ({ ...state, isLoading: true, error: null }));

    try {
      const data = await chatApi.searchChat(query);

      store.update((state) => ({
        ...state,
        searchResults: data,
        isLoading: false,
      }));
    } catch (error) {

      store.update((state) => ({
        ...state,
        isLoading: false,
        error: error instanceof Error ? error.message : "Failed to search",
      }));
    }
  },

  clearSearch() {
    store.update((state) => ({ ...state, searchResults: null }));
  },

  setActiveConversation(conversationId: string | null) {
    store.update((state) => ({
      ...state,
      activeConversationId: conversationId,
    }));

    if (conversationId) {
      this.loadMessages(conversationId);
    }
  },

  initWebSocket() {
    store.update((state) => {
      if (state.websocket) {
        state.websocket.close();
      }

      try {
        const boundHandler = this.handleWebSocketMessage.bind(this);
        const ws = chatApi.setupChatWebSocket(boundHandler);
        return { ...state, websocket: ws };
      } catch (error) {

        return { ...state, websocket: null };
      }
    });
  },

  handleWebSocketMessage(data: WebSocketMessage) {
    if (!data || !data.type) return;

    switch (data.type) {
      case "new_message":
        this.handleNewMessage(data.message);
        break;

      case "message_deleted":
        this.handleMessageDeleted(data.message_id, data.conversation_id);
        break;

      case "conversation_updated":
        this.loadConversation(data.conversation_id);
        break;

      case "conversation_deleted":
        this.handleConversationDeleted(data.conversation_id);
        break;

      default:

    }
  },

  handleNewMessage(message: Message) {
    store.update((state) => {
      const existingMessages = state.messages[message.conversation_id] || [];

      const isDuplicate = existingMessages.some((m) => m.id === message.id);
      if (isDuplicate) return state;

      const conversations = state.conversations.map((c) => {
        if (c.id === message.conversation_id) {
          return {
            ...c,
            last_message_preview: message.content || "Attachment",
            last_message_time: message.created_at,
          };
        }
        return c;
      });

      return {
        ...state,
        messages: {
          ...state.messages,
          [message.conversation_id]: [...existingMessages, message],
        },
        conversations,
      };
    });
  },

  handleMessageDeleted(messageId: string, conversationId: string) {
    store.update((state) => {
      const messages = state.messages[conversationId] || [];
      const updatedMessages = messages.map((msg) => {
        if (msg.id === messageId) {
          return { ...msg, is_deleted: true, content: "" };
        }
        return msg;
      });

      return {
        ...state,
        messages: {
          ...state.messages,
          [conversationId]: updatedMessages,
        },
      };
    });
  },

  handleConversationDeleted(conversationId: string) {
    store.update((state) => {
      const newActiveId =
        state.activeConversationId === conversationId
          ? null
          : state.activeConversationId;

      const conversations = state.conversations.filter(
        (c) => c.id !== conversationId
      );

      const { [conversationId]: _, ...messages } = state.messages;

      return {
        ...state,
        conversations,
        messages,
        activeConversationId: newActiveId,
      };
    });
  },

  cleanup() {
    store.update((state) => {
      if (state.websocket) {
        state.websocket.close();
      }

      return initialState;
    });
  },
};

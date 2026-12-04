<script lang="ts">
  import { onMount } from "svelte";
  import { getChatDisplayName } from "../../lib/utils/chatUtils";
  import {
    getChats,
    getChatDetails,
    getMessages,
    sendMessage,
    unsendMessage,
    createChat,
    deleteChat,
    addParticipant,
    removeParticipant,
    type Chat,
    type Message,
  } from "../../services/chatApi";
  import { searchUsers } from "../../services/profileApi";
  import { uploadFile } from "../../lib/utils/uploadFile";
  import AuthenticatedLayout from "@/components/shared/AuthenticatedLayout.svelte";
  import LoadingSkeleton from "../../components/shared/LoadingSkeleton.svelte";
  import ChatMessage from "../../components/chat/ChatMessage.svelte";
  import ChatListItem from "../../components/chat/ChatListItem.svelte";
  import ChatInput from "../../components/chat/ChatInput.svelte";
  import ChatHeader from "../../components/chat/ChatHeader.svelte";
  import NewChatModal from "../../components/chat/NewChatModal.svelte";
  import AddParticipantModal from "../../components/chat/AddParticipantModal.svelte";
  import ParticipantModal from "../../components/chat/ParticipantModal.svelte";
  import WebSocketStatus from "../../components/chat/WebSocketStatus.svelte";
  let chats: Chat[] = [];
  let filteredChats: Chat[] = [];
  let messages: Message[] = [];
  let filteredMessages: Message[] = [];
  let selectedChat: Chat | null = null;
  let messageContent: string = "";
  let isLoading: boolean = true;
  let isSending: boolean = false;
  let searchQuery: string = "";
  let messageSearchQuery: string = "";
  let newChatName: string = "";
  let isGroup: boolean = false;
  let userSearchQuery: string = "";
  let userSearchResults: any[] = [];
  let selectedUsers: any[] = [];
  let showNewChatModal: boolean = false;
  let showAddParticipantModal: boolean = false;
  let showParticipantsModal: boolean = false;
  let ws: WebSocket | null = null;
  let selectedFile: File | null = null;
  let isUploading: boolean = false;
  let uploadProgress: number = 0;
  let wsConnectionStatus:
    | "connecting"
    | "connected"
    | "disconnected"
    | "error" = "disconnected";
  let reconnectAttempts: number = 0;
  const maxReconnectAttempts: number = 5;

  let typingUsers: Record<string, { username: string; timestamp: number }> = {};
  const TYPING_TIMEOUT = 3000;
  let typingIndicatorTimer: ReturnType<typeof setTimeout> | null = null;

  const joinedChatRooms: Set<string> = new Set();

  $: filteredChats = chats.filter((chat) => {
    if (!searchQuery.trim()) return true;
    const query = searchQuery.toLowerCase();
    const chatName = getChatDisplayName(chat, currentUserId).toLowerCase();
    const lastMessage = chat.last_message?.content?.toLowerCase() || "";
    return chatName.includes(query) || lastMessage.includes(query);
  });

  $: if (ws && ws.readyState === WebSocket.OPEN && chats.length > 0) {
    chats.forEach((chat) => {
      if (chat && chat.id && !joinedChatRooms.has(chat.id)) {
        try {
          ws?.send(
            JSON.stringify({
              type: "join_chat",
              data: { chat_id: chat.id },
            })
          );
          joinedChatRooms.add(chat.id);
        } catch (error) {}
      }
    });
  }

  $: filteredMessages = messages.filter((message) => {
    if (!messageSearchQuery.trim()) return true;
    const query = messageSearchQuery.toLowerCase();
    return message.content.toLowerCase().includes(query);
  });

  async function handleClearAllChats() {
    if (chats.length === 0) {
      alert("No chats to clear");
      return;
    }

    try {
      isLoading = true;
      let deletedCount = 0;
      let failedCount = 0;

      for (const chat of chats) {
        try {
          const response = await deleteChat(chat.id);
          if (response.status === "success") {
            deletedCount++;
          } else {
            failedCount++;
          }
        } catch (error) {
          failedCount++;
        }
      }

      const data = await getChats();
      if (data.status === "success") {
        chats = extractChats(data);
        selectedChat = null;

        const url = new URL(window.location.href);
        url.searchParams.delete("chatId");
        window.history.pushState({}, "", url.toString());
      }
      if (failedCount === 0) {
        showSuccessNotification(
          `Successfully deleted all ${deletedCount} conversation(s)`
        );
      } else {
        showErrorNotification(
          `Deleted ${deletedCount} conversation(s), failed to delete ${failedCount} conversation(s)`
        );
      }
    } catch (error) {
      showErrorNotification("Failed to clear conversations. Please try again.");
    } finally {
      isLoading = false;
    }
  }
  function extractChats(data: any) {
    const chatsList =
      data?.data?.data?.chats || data?.data?.chats || data?.chats || [];

    const uniqueChatsMap = new Map();

    chatsList.forEach((chat: any) => {
      if (chat && chat.id) {
        uniqueChatsMap.set(chat.id, chat);
      }
    });

    return Array.from(uniqueChatsMap.values());
  }

  function findExistingDirectChat(userId: string): Chat | undefined {
    return chats.find(
      (chat) =>
        !chat.is_group && chat.participants.some((p) => p.user_id === userId)
    );
  }
  function extractChat(data: any) {
    const result =
      data?.data?.data?.chat ||
      data?.data?.chat ||
      data?.chat ||
      data?.data?.data ||
      data?.data ||
      null;
    return result;
  }
  function parseProtoTimestamp(ts: any): string {
    if (!ts) return "";

    if (typeof ts === "string") {
      return ts;
    }

    if (typeof ts === "object") {
      if (ts.seconds !== undefined) {
        const milliseconds =
          ts.seconds * 1000 + Math.floor((ts.nanos || 0) / 1e6);
        return new Date(milliseconds).toISOString();
      } else if (ts.time !== undefined) {
        return ts.time;
      } else if (ts.date !== undefined) {
        return ts.date;
      }
    }

    return new Date().toISOString();
  }
  function extractMessages(data: any): any[] {
    const msgs =
      data?.data?.data?.messages ||
      data?.data?.messages ||
      data?.messages ||
      [];

    const mappedMsgs = msgs.map((msg: any) => ({
      ...msg,
      created_at: parseProtoTimestamp(msg.created_at),
    }));

    return mappedMsgs.sort((a: any, b: any) => {
      const dateA = new Date(a.created_at).getTime();
      const dateB = new Date(b.created_at).getTime();
      return dateA - dateB;
    });
  }

  async function initializeChat() {
    if (!currentUserId) {
      isLoading = false;
      return;
    }

    isLoading = true;
    try {
      const data = await getChats();
      if (data.status === "success") {
        chats = extractChats(data);
      } else {
        chats = [];
      }
    } catch (error) {
      chats = [];
    } finally {
      isLoading = false;
    }

    const urlParams = new URLSearchParams(window.location.search);
    const chatId = urlParams.get("chatId");
    if (chatId) {
      await selectChat(chatId);
    }

    setupWebSocket();
  }
  onMount(async () => {
    if (isAuthReady && currentUserId) {
      await initializeChat();
    }
  });

  onMount(() => {
    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape" && searchQuery.trim()) {
        event.preventDefault();
        searchQuery = "";
      }
    }

    document.addEventListener("keydown", handleKeyDown);

    return () => {
      document.removeEventListener("keydown", handleKeyDown);
    };
  });
  async function setupWebSocket() {
    if (ws) {
      ws.close();
      ws = null;
    }

    wsConnectionStatus = "connecting";

    const wsBaseUrl = import.meta.env.VITE_WS_BASE_URL || "localhost:8080";
    const wsProtocol = window.location.protocol === "https:" ? "wss:" : "ws:";
    const wsUrl = `${wsProtocol}//${wsBaseUrl}/ws/chat?user_id=${encodeURIComponent(currentUserId)}`;

    if (!currentUserId) {
      console.error(
        "Cannot establish WebSocket connection: No user ID available"
      );
      wsConnectionStatus = "error";
      return;
    }

    try {
      ws = new WebSocket(wsUrl);

      const connectionTimeout = setTimeout(() => {
        if (wsConnectionStatus === "connecting") {
          wsConnectionStatus = "error";
          ws?.close();
          attemptReconnect();
        }
      }, 5000);
      ws.onopen = () => {
        console.debug(
          "Browser session connecting with",
          chats.length,
          "existing chats"
        );
        wsConnectionStatus = "connected";
        reconnectAttempts = 0;
        clearTimeout(connectionTimeout);

        joinAllUserChats();
      };
      ws.onmessage = (event) => {
        try {
          const msg = JSON.parse(event.data);

          if (msg.type === "new_message") {
            if (selectedChat && msg.data.chat_id === selectedChat.id) {
              const newMessage = msg.data;
              if (newMessage && newMessage.id) {
                const isDuplicate = messages.some(
                  (m) => m.id === newMessage.id
                );
                if (!isDuplicate) {
                  if (
                    typeof newMessage.created_at === "object" &&
                    newMessage.created_at !== null
                  ) {
                    newMessage.created_at = parseProtoTimestamp(
                      newMessage.created_at
                    );
                  }

                  messages = [...messages, newMessage];

                  setTimeout(() => {
                    const messagesContainer =
                      document.getElementById("messages-container");
                    if (messagesContainer) {
                      messagesContainer.scrollTop =
                        messagesContainer.scrollHeight;
                    }
                  }, 100);
                }
              }
            }

            console.log(
              "Updating chat list for all browsers - message from:",
              msg.data.sender_id
            );

            if (
              msg.data.sender_id !== currentUserId &&
              (!selectedChat || msg.data.chat_id !== selectedChat.id)
            ) {
              const foundChat = chats.find((c) => c.id === msg.data.chat_id);
              const chatName = foundChat
                ? getChatDisplayName(foundChat, currentUserId)
                : "Chat";
              const senderName = msg.data.sender_name || "Someone";
              showInfoNotification(
                `New message from ${senderName} in "${chatName}"`
              );
            }

            getChats()
              .then((data) => {
                if (data.status === "success") {
                  console.log(
                    "Successfully updated chat list with latest messages"
                  );

                  const newChats = extractChats(data);

                  if (selectedChat) {
                    const updatedSelectedChat = newChats.find(
                      (c) => c.id === selectedChat?.id
                    );
                    if (updatedSelectedChat) {
                      selectedChat = updatedSelectedChat;
                    }
                  }

                  chats = newChats;
                } else {
                }
              })
              .catch((error) => {});
          } else if (msg.type === "chat_update") {
            // Handle chat updates (participant changes, etc.)

            // If we have a selected chat and this update is for the current chat
            if (
              selectedChat &&
              msg.data &&
              msg.data.chat_id === selectedChat.id
            ) {
              // Get the updated chat details specifically for this chat
              getChatDetails(selectedChat.id)
                .then((data) => {
                  if (data.status === "success") {
                    const updatedChat = extractChat(data);

                    console.log(
                      "Previous participant count:",
                      selectedChat?.participants?.length
                    );
                    console.log(
                      "New participant count:",
                      updatedChat?.participants?.length
                    );

                    // Force Svelte reactivity by creating new object reference
                    selectedChat = { ...updatedChat };

                    // Also update the chats array
                    chats = chats.map((chat) =>
                      chat.id === updatedChat.id ? { ...updatedChat } : chat
                    );

                    console.log(
                      "UI should update: selectedChat updated with new participants"
                    );

                    // Show notification for participant changes
                    if (
                      msg.data.type === "participant_added" &&
                      msg.data.added_participant_id !== currentUserId
                    ) {
                      showInfoNotification(
                        "A new participant has been added to the chat"
                      );
                    } else if (
                      msg.data.type === "participant_removed" &&
                      msg.data.removed_participant_id !== currentUserId
                    ) {
                      showInfoNotification(
                        "A participant has been removed from the chat"
                      );
                    }
                  } else {
                    console.error(
                      "Failed to get updated chat details:",
                      data.error
                    );
                  }
                })
                .catch((error) => {
                  console.error(
                    "Error getting chat details after chat_update:",
                    error
                  );
                });
            } else {
              // Fallback: refresh all chats if no specific chat is selected
              getChats()
                .then((data) => {
                  if (data.status === "success") {
                    const updatedChats = extractChats(data);
                    chats = updatedChats;

                    if (selectedChat) {
                      const updatedSelectedChat = updatedChats.find(
                        (c) => c.id === selectedChat?.id
                      );
                      if (updatedSelectedChat) {
                        selectedChat = updatedSelectedChat;
                      }
                    }
                  }
                })
                .catch((error) => {
                  console.error(
                    "Error updating chat list after chat_update:",
                    error
                  );
                });
            }
          } else if (msg.type === "typing") {
            if (
              msg.data &&
              msg.data.user_id &&
              msg.data.chat_id &&
              msg.data.username
            ) {
              handleTypingEvent(
                msg.data.user_id,
                msg.data.chat_id,
                msg.data.username
              );
            } else {
              console.warn(
                "Received typing event with missing data:",
                msg.data
              );
            }
          }
        } catch (error) {}
      };
      ws.onclose = (event) => {
        // Only log detailed info for unexpected closures
        if (event.code !== 1000 && event.code !== 1001) {
          console.log(
            "WebSocket connection closed unexpectedly:",
            event.code,
            event.reason
          );
        } else {
          console.debug(
            "WebSocket connection closed normally:",
            event.code,
            event.reason
          );
        }
        wsConnectionStatus = "disconnected";
        ws = null;

        // Only attempt reconnect for unexpected closures
        if (
          event.code !== 1000 &&
          event.code !== 1001 &&
          reconnectAttempts < maxReconnectAttempts
        ) {
          attemptReconnect();
        }
      };
      ws.onerror = (error) => {
        // Only log errors if we're not already trying to reconnect
        // and if this isn't just a normal connection closure
        if (
          wsConnectionStatus !== "error" &&
          ws &&
          ws.readyState !== WebSocket.CLOSED
        ) {
        }
        wsConnectionStatus = "error";

        // Only attempt reconnect if we haven't started trying yet
        if (reconnectAttempts === 0) {
          attemptReconnect();
        }
      };
    } catch (error) {
      wsConnectionStatus = "error";
    }
  }
  function attemptReconnect() {
    if (reconnectAttempts >= maxReconnectAttempts) {
      return;
    }

    reconnectAttempts++;
    const delay = Math.min(1000 * Math.pow(2, reconnectAttempts - 1), 30000);

    console.debug(
      `WebSocket reconnecting in ${delay}ms (attempt ${reconnectAttempts}/${maxReconnectAttempts})`
    );

    setTimeout(() => {
      if (wsConnectionStatus !== "connected") {
        setupWebSocket();
      }
    }, delay);
  }
  function cleanupWebSocket() {
    if (ws) {
      ws.close(1000, "Component unmounting");
      ws = null;
    }
    wsConnectionStatus = "disconnected";

    joinedChatRooms.clear();
  }

  function joinAllUserChats() {
    if (ws && ws.readyState === WebSocket.OPEN) {
      if (chats.length > 0) {
        joinedChatRooms.clear();

        chats.forEach((chat) => {
          if (chat && chat.id) {
            try {
              ws?.send(
                JSON.stringify({
                  type: "join_chat",
                  data: { chat_id: chat.id },
                })
              );
              joinedChatRooms.add(chat.id);
            } catch (error) {}
          }
        });

        showSuccessNotification(
          `Real-time messaging connected (${chats.length} chats)`
        );
      } else {
        showSuccessNotification("Real-time messaging connected");
      }
    } else {
    }
  }

  function joinChatRoom(chatId: string) {
    if (
      ws &&
      ws.readyState === WebSocket.OPEN &&
      chatId &&
      !joinedChatRooms.has(chatId)
    ) {
      try {
        ws?.send(
          JSON.stringify({
            type: "join_chat",
            data: { chat_id: chatId },
          })
        );
        joinedChatRooms.add(chatId);
      } catch (error) {}
    }
  }

  async function selectChat(chatId: string) {
    try {
      selectedChat = null;
      messages = [];

      const url = new URL(window.location.href);
      url.searchParams.set("chatId", chatId);
      window.history.pushState({}, "", url.toString());

      const chatData = await getChatDetails(chatId);

      if (chatData.status === "success") {
        const extractedChat = extractChat(chatData);

        if (extractedChat && extractedChat.id) {
          selectedChat = extractedChat;

          await loadMessages(chatId);
        } else {
        }
      } else {
      }
    } catch (error) {}
  }
  async function loadMessages(chatId: string) {
    try {
      const data = await getMessages(chatId);

      if (data.status === "success") {
        messages = extractMessages(data);
      } else {
        messages = [];
      }

      setTimeout(() => {
        const messagesContainer = document.getElementById("messages-container");
        if (messagesContainer) {
          messagesContainer.scrollTop = messagesContainer.scrollHeight;
        }
      }, 100);
    } catch (error) {
      messages = [];
    }
  }
  async function handleSendMessage(
    type: "TEXT" | "IMAGE" | "VIDEO" | "GIF" = "TEXT",
    mediaURL = ""
  ) {
    if ((!messageContent.trim() && !mediaURL) || !selectedChat) return;
    try {
      isSending = true;

      let finalContent = messageContent;

      if (mediaURL && messageContent.trim()) {
        finalContent = messageContent;
      } else if (mediaURL && !messageContent.trim()) {
        finalContent = "";
      } else if (!mediaURL && messageContent.trim()) {
        finalContent = messageContent;
      }

      const messageData = {
        chat_id: selectedChat.id,
        content: finalContent,
        type: type.toLowerCase() as "text" | "image" | "video" | "gif",
        media_url: mediaURL,
      };

      const response = await sendMessage(messageData);

      if (response.status === "success") {
        messageContent = "";
        selectedFile = null;
        await loadMessages(selectedChat.id);
      } else {
        alert(`Failed to send message: ${response.error}`);
      }

      isSending = false;
    } catch (error) {
      alert("Failed to send message. Please try again.");
      isSending = false;
    }
  }
  async function handleCreateChat() {
    try {
      if (!isGroup && selectedUsers.length !== 1) {
        alert("For direct messages, please select exactly one user");
        return;
      }

      if (isGroup) {
        if (selectedUsers.length < 2) {
          alert("For group chat, select at least 2 users");
          return;
        }

        if (!newChatName.trim()) {
          alert("Please enter a name for the group chat");
          return;
        }
      }

      const participants = selectedUsers.map((u) => u.id || u.ID);
      const userName =
        selectedUsers[0]?.name || selectedUsers[0]?.Name || "User";

      if (!isGroup) {
        const existingChat = findExistingDirectChat(participants[0]);
        if (existingChat) {
          newChatName = "";
          isGroup = false;
          selectedUsers = [];
          userSearchQuery = "";
          userSearchResults = [];
          showNewChatModal = false;

          await selectChat(existingChat.id);
          return;
        }
      }

      const response = await createChat({
        name: isGroup ? newChatName : userName,
        is_group: isGroup,
        participants,
      });

      if (response.status === "error") {
        alert(`Error creating chat: ${response.error}`);
        return;
      }

      newChatName = "";
      isGroup = false;
      selectedUsers = [];
      userSearchQuery = "";
      userSearchResults = [];
      showNewChatModal = false;

      const data = await getChats();

      if (data.status === "success") {
        chats = extractChats(data);

        const createdChat = extractChat(response);

        if (createdChat && createdChat.id) {
          joinChatRoom(createdChat.id);
          await selectChat(createdChat.id);
        }
      } else {
      }
    } catch (error) {
      alert("Failed to create chat. Please try again.");
    }
  }
  async function handleRemoveParticipant(participantId: string) {
    if (!selectedChat) return;

    const participant = selectedChat.participants.find(
      (p) => p.user_id === participantId
    );
    const participantName = participant?.username || "this participant";

    try {
      const response = await removeParticipant(selectedChat.id, participantId);

      if (response.status === "success") {
        // Get updated chat details
        const chatData = await getChatDetails(selectedChat.id);
        if (chatData.status === "success") {
          const updatedChat = extractChat(chatData);

          // Force Svelte reactivity by creating new object reference
          selectedChat = { ...updatedChat };

          // Update the chats array with new reference to trigger reactivity
          chats = chats.map((chat) =>
            chat.id === updatedChat.id ? { ...updatedChat } : chat
          );

          console.log(
            "UI should update: participant removed, new count:",
            selectedChat.participants.length
          );
          showSuccessNotification(
            `${participantName} has been removed from the chat.`
          );
        }
      } else {
        showErrorNotification(
          `Failed to remove participant: ${response.error}`
        );
      }
    } catch (error) {
      showErrorNotification("Failed to remove participant. Please try again.");
    }
  }

  async function handleDeleteChat() {
    if (!selectedChat) return;

    try {
      const response = await deleteChat(selectedChat.id);
      if (response.status === "success") {
        selectedChat = null;
        const data = await getChats();
        if (data.status === "success") {
          chats = extractChats(data);
        }

        const url = new URL(window.location.href);
        url.searchParams.delete("chatId");
        window.history.pushState({}, "", url.toString());

        showSuccessNotification("Chat deleted successfully");
      } else {
        showErrorNotification(`Failed to delete chat: ${response.error}`);
      }
    } catch (error) {
      showErrorNotification("Failed to delete chat. Please try again.");
    }
  }
  async function handleUnsendMessage(messageId: string) {
    if (!selectedChat) return;

    // Find the message
    const message = messages.find((m) => m.id === messageId);
    if (!message) {
      showErrorNotification("Message not found");
      return;
    }

    // Check if message is within the time limit to unsend
    const messageTime = new Date(message.created_at).getTime();
    const currentTime = new Date().getTime();
    const timeDiffInSeconds = (currentTime - messageTime) / 1000;

    if (timeDiffInSeconds > 60) {
      showErrorNotification(
        "You can only unsend messages within 1 minute of sending"
      );
      return;
    }

    try {
      const response = await unsendMessage(messageId);

      if (response.status === "success") {
        await loadMessages(selectedChat.id);
        showSuccessNotification("Message unsent successfully");
      } else {
        showErrorNotification(`Failed to unsend message: ${response.error}`);
      }
    } catch (error) {
      showErrorNotification("Failed to unsend message. Please try again.");
    }
  }
  async function handleUserSearch() {
    if (!userSearchQuery.trim()) {
      userSearchResults = [];
      return;
    }

    try {
      console.log("Calling searchUsers with params:", {
        query: userSearchQuery,
        page: 1,
        limit: 10,
      });

      const res = await searchUsers(userSearchQuery, 1, 10);

      if (res.status === "success") {
        // Try multiple possible data structures
        const users =
          res.data?.data?.users || res.data?.users || res.data || [];

        if (users.length > 0) {
        }

        userSearchResults = users;
      } else {
        userSearchResults = [];
      }
    } catch (error) {
      userSearchResults = [];
    }
  }
  function toggleUserSelect(user: any) {
    const userId = user.id || user.ID;
    if (!userId) {
      return;
    }

    if (isGroup) {
      const existingIndex = selectedUsers.findIndex(
        (u) => (u.id || u.ID) === userId
      );
      if (existingIndex >= 0) {
        selectedUsers = selectedUsers.filter((_, i) => i !== existingIndex);
      } else {
        selectedUsers = [...selectedUsers, user];
      }
    } else {
      if (isUserSelected(user)) {
        selectedUsers = [];
      } else {
        selectedUsers = [user];
      }
    }
  }
  function isUserSelected(user: any) {
    const userId = user.id || user.ID;
    return userId && selectedUsers.some((u) => (u.id || u.ID) === userId);
  }

  function isParticipant(user: any, chat: Chat): boolean {
    if (!chat || !chat.participants) return false;
    const userId = user.id || user.ID;
    return chat.participants.some((p) => p.user_id === userId);
  }
  async function addUserToChat(user: any, chat: Chat) {
    if (!chat) return;

    const userId = user.id || user.ID;
    if (!userId) {
      return;
    }
    try {
      const response = await addParticipant(chat.id, userId);

      if (response.status === "success") {
        // Get updated chat details
        const chatData = await getChatDetails(chat.id);
        if (chatData.status === "success") {
          const updatedChat = extractChat(chatData);
          // Update the selected chat if it's the same chat - force reactivity with spread operator
          if (selectedChat && selectedChat.id === chat.id) {
            selectedChat = { ...updatedChat };
          }

          // Update the chats array to reflect the change in the sidebar - force reactivity with spread operator
          chats = chats.map((chatItem) =>
            chatItem.id === chat.id ? { ...updatedChat } : chatItem
          );
          console.log(
            "UI should update: participant added, new count:",
            selectedChat?.participants.length
          );

          const userName = user.name || user.Name || "User";
          showSuccessNotification(`${userName} has been added to the chat.`);

          // Close modal and reset search
          showAddParticipantModal = false;
          userSearchQuery = "";
          userSearchResults = [];
        }
      } else {
        showErrorNotification(`Failed to add participant: ${response.error}`);
      }
    } catch (error) {
      showErrorNotification("Failed to add participant. Please try again.");
    }
  }
  import { authStore } from "../../stores/authStore";
  let currentUserId = "";
  let currentUserName = "";
  let isAuthReady = false;

  // Responsive state management
  let innerWidth = 0;
  let showMobileChatList = true;
  $: isMobile = innerWidth < 768;
  $: isTablet = innerWidth >= 768 && innerWidth < 1024;
  $: isDesktop = innerWidth >= 1024;

  // Mobile navigation management
  function navigateToChat(chatId: string) {
    if (isMobile) {
      showMobileChatList = false;
    }
    selectChat(chatId);
  }

  function navigateBackToList() {
    if (isMobile) {
      showMobileChatList = true;
      selectedChat = null;
      const url = new URL(window.location.href);
      url.searchParams.delete("chatId");
      window.history.pushState({}, "", url.toString());
    }
  }

  const unsubscribe = authStore.subscribe((auth) => {
    const newUserId = auth.user?.id || "";
    const wasAuthReady = isAuthReady;

    currentUserId = newUserId;
    currentUserName = auth.user?.name || "";
    isAuthReady = !auth.isLoading;

    if (!wasAuthReady && isAuthReady && currentUserId) {
      initializeChat();
    }
  });

  onMount(() => {
    return () => {
      unsubscribe();
      cleanupWebSocket();
    };
  });
  async function handleFileUpload(file: File): Promise<string> {
    if (!file) return "";

    try {
      isUploading = true;
      uploadProgress = 0;

      const uploadedUrl = await uploadFile(file, "chat");

      if (!uploadedUrl) {
        throw new Error("Failed to upload file to storage - no URL returned");
      }

      uploadProgress = 100;
      isUploading = false;

      return uploadedUrl;
    } catch (error) {
      alert("Failed to upload file. Please try again.");
      isUploading = false;
      return "";
    }
  }
  async function handleFileSelect(event: CustomEvent) {
    const { file, type } = event.detail;

    if (!file || !selectedChat) {
      return;
    }

    try {
      const hasTextContent = messageContent.trim().length > 0;

      const mediaURL = await handleFileUpload(file);

      if (!mediaURL) {
        return;
      }

      if (hasTextContent) {
        const includeText = confirm(
          `You have typed "${messageContent}". Do you want to send this text with your ${type.toLowerCase()}?`
        );
        if (!includeText) {
          messageContent = "";
        }
      }

      await handleSendMessage(type, mediaURL);
    } catch (error) {
      alert("Failed to upload and send file. Please try again.");
    }
  }

  let notifications: {
    id: string;
    type: "success" | "error" | "info";
    message: string;
  }[] = [];

  function showSuccessNotification(message: string) {
    const id = Date.now().toString();
    notifications = [...notifications, { id, type: "success", message }];
    setTimeout(() => {
      notifications = notifications.filter((n) => n.id !== id);
    }, 5000);
  }

  function showErrorNotification(message: string) {
    const id = Date.now().toString();
    notifications = [...notifications, { id, type: "error", message }];
    setTimeout(() => {
      notifications = notifications.filter((n) => n.id !== id);
    }, 5000);
  }

  function showInfoNotification(message: string) {
    const id = Date.now().toString();
    notifications = [...notifications, { id, type: "info", message }];
    setTimeout(() => {
      notifications = notifications.filter((n) => n.id !== id);
    }, 5000);
  }

  function closeNotification(id: string) {
    notifications = notifications.filter((n) => n.id !== id);
  }

  function handleTypingEvent(userId: string, chatId: string, username: string) {
    if (
      !selectedChat ||
      selectedChat.id !== chatId ||
      userId === currentUserId
    ) {
      console.log("Ignoring typing event", {
        userId,
        chatId,
        username,
        selectedChat: selectedChat?.id,
        isCurrentUser: userId === currentUserId,
      });
      return;
    }

    typingUsers = {
      ...typingUsers,
      [userId]: { username, timestamp: Date.now() },
    };

    if (typingIndicatorTimer) {
      clearTimeout(typingIndicatorTimer);
    }

    typingIndicatorTimer = setTimeout(() => {
      const now = Date.now();
      const updatedTypingUsers: Record<
        string,
        { username: string; timestamp: number }
      > = {};

      Object.entries(typingUsers).forEach(([id, data]) => {
        if (now - data.timestamp < TYPING_TIMEOUT) {
          updatedTypingUsers[id] = data;
        }
      });

      typingUsers = updatedTypingUsers;
    }, 1000);
  }

  function sendTypingEvent() {
    if (ws && ws.readyState === WebSocket.OPEN && selectedChat) {
      console.log("Sending typing event", {
        chat_id: selectedChat.id,
        user_id: currentUserId,
        username: currentUserName,
      });

      try {
        ws?.send(
          JSON.stringify({
            type: "typing",
            data: {
              chat_id: selectedChat.id,
              user_id: currentUserId,
              username: currentUserName,
            },
          })
        );
      } catch (error) {}
    } else {
      console.log("Cannot send typing event:", {
        wsExists: !!ws,
        wsState: ws ? ws.readyState : "no ws",
        wsOpen: ws ? ws.readyState === WebSocket.OPEN : false,
        chatSelected: !!selectedChat,
      });
    }
  }

  function getActiveTypingUsers(): string[] {
    const now = Date.now();
    const activeUsers = Object.entries(typingUsers)
      .filter(([_, data]) => now - data.timestamp < TYPING_TIMEOUT)
      .map(([_, data]) => data.username);

    return activeUsers;
  }
</script>

<svelte:window bind:innerWidth />

<svelte:head>
  <title>Messages | AY.com</title>
</svelte:head>

<main class="chat-page">
  <!-- WebSocket Status Indicator -->
  <WebSocketStatus
    connectionStatus={wsConnectionStatus}
    on:reconnect={setupWebSocket}
  />
  <AuthenticatedLayout showRightSidebar={false}>
    {#snippet children()}
      <!-- Chat page specific wrapper for full width -->
      <div class="chat-page-wrapper">
        <div class="chat-container">
          <!-- Left sidebar - Chat list -->
          <div
            class="chat-sidebar"
            class:mobile-hidden={isMobile && !showMobileChatList}
          >
            <div class="chat-sidebar-header">
              <h2>Pesan</h2>
              <div class="header-actions">
                <button
                  type="button"
                  class="clear-all-button"
                  aria-label="Hapus semua percakapan"
                  on:click={handleClearAllChats}
                  title="Hapus semua percakapan"
                >
                  🗑️
                </button>
                <button
                  type="button"
                  class="new-chat-button"
                  aria-label="New chat"
                  on:click={() => (showNewChatModal = true)}
                >
                  +
                </button>
              </div>
            </div>

            <div class="search-container">
              <input
                type="text"
                placeholder="Filter conversations..."
                bind:value={searchQuery}
                on:input={() => {}}
              />
              {#if searchQuery.trim()}
                <button
                  type="button"
                  class="clear-search-button"
                  aria-label="Clear search"
                  on:click={() => (searchQuery = "")}
                >
                  ×
                </button>
              {:else}
                <button type="button" class="search-button" aria-label="Search">
                  🔍
                </button>
              {/if}
            </div>
            <div class="chat-list">
              {#if isLoading}
                <LoadingSkeleton />
                <LoadingSkeleton />
                <LoadingSkeleton />
                <LoadingSkeleton />
                <LoadingSkeleton />
              {:else if filteredChats.length === 0 && searchQuery.trim()}
                <div class="empty-state">
                  <p>No conversations found</p>
                  <p class="search-hint">Try a different search term</p>
                </div>
              {:else if chats.length === 0}
                <div class="empty-state">
                  <p>No conversations yet</p>
                  <button
                    type="button"
                    on:click={() => (showNewChatModal = true)}
                    >Start a new chat</button
                  >
                </div>
              {:else}
                {#each filteredChats as chat}
                  <ChatListItem
                    {chat}
                    isActive={!!selectedChat && selectedChat.id === chat.id}
                    {currentUserId}
                    on:click={() => navigateToChat(chat.id)}
                  />
                {/each}
              {/if}
            </div>
          </div>
          <!-- Right content - Messages -->
          <div
            class="chat-content"
            class:mobile-hidden={isMobile && showMobileChatList}
          >
            {#if selectedChat}
              <!-- Chat Header -->
              <ChatHeader
                {selectedChat}
                {currentUserId}
                on:addParticipant={() => (showAddParticipantModal = true)}
                on:deleteChat={handleDeleteChat}
                on:removeParticipant={(e) =>
                  handleRemoveParticipant(e.detail.userId)}
                on:viewAllParticipants={() => (showParticipantsModal = true)}
              />

              <!-- Mobile back button -->
              {#if isMobile}
                <div class="mobile-chat-header">
                  <button
                    type="button"
                    class="back-button"
                    on:click={navigateBackToList}
                  >
                    <svg
                      xmlns="http://www.w3.org/2000/svg"
                      viewBox="0 0 24 24"
                      width="24"
                      height="24"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2"
                      stroke-linecap="round"
                      stroke-linejoin="round"
                    >
                      <line x1="19" y1="12" x2="5" y2="12"></line>
                      <polyline points="12 19 5 12 12 5"></polyline>
                    </svg>
                    Back to chats
                  </button>
                </div>
              {/if}

              <!-- Message Search -->
              <div class="message-search-container">
                <input
                  type="text"
                  placeholder="Search messages in this chat..."
                  bind:value={messageSearchQuery}
                  class="message-search-input"
                />
                {#if messageSearchQuery.trim()}
                  <button
                    type="button"
                    class="clear-message-search"
                    aria-label="Clear message search"
                    on:click={() => (messageSearchQuery = "")}
                  >
                    ×
                  </button>
                  <span class="search-results-count">
                    {filteredMessages.length} of {messages.length} messages
                  </span>
                {:else}
                  <span class="search-icon">🔍</span>
                {/if}
              </div>
              <div id="messages-container" class="messages-container">
                <!-- Messages now displayed in chronological order (latest to newest) -->
                {#if messages.length === 0}
                  <div class="empty-messages">
                    <p>No messages yet</p>
                    <p>Start the conversation by sending a message</p>
                  </div>
                {:else if filteredMessages.length === 0 && messageSearchQuery.trim()}
                  <div class="empty-messages">
                    <p>No messages found</p>
                    <p>Try a different search term</p>
                  </div>
                {:else}
                  {#each filteredMessages as message}
                    <ChatMessage
                      {message}
                      {currentUserId}
                      onUnsend={handleUnsendMessage}
                    />
                  {/each}
                {/if}

                <!-- Typing indicator -->
                {#if getActiveTypingUsers().length > 0}
                  <div class="typing-indicator">
                    <div class="typing-animation">
                      <span></span>
                      <span></span>
                      <span></span>
                    </div>
                    <div class="typing-text">
                      {#if getActiveTypingUsers().length === 1}
                        <span>{getActiveTypingUsers()[0]} is typing...</span>
                      {:else if getActiveTypingUsers().length === 2}
                        <span
                          >{getActiveTypingUsers()[0]} and {getActiveTypingUsers()[1]}
                          are typing...</span
                        >
                      {:else}
                        <span>Several people are typing...</span>
                      {/if}
                    </div>
                  </div>
                {/if}
              </div>
              <ChatInput
                bind:messageContent
                {isSending}
                {isUploading}
                {uploadProgress}
                onSend={() => handleSendMessage()}
                on:fileselect={handleFileSelect}
                on:input={sendTypingEvent}
              />
            {:else}
              <div class="no-chat-selected">
                {#if isMobile}
                  <div class="mobile-welcome">
                    <h3>Welcome to Messages</h3>
                    <p>Select a conversation from the list to start chatting</p>
                    <button
                      type="button"
                      class="mobile-new-chat-btn"
                      on:click={() => (showNewChatModal = true)}
                    >
                      Start New Chat
                    </button>
                  </div>
                {:else}
                  <div class="desktop-welcome">
                    <h3>Select a conversation</h3>
                    <p>
                      Choose from your existing conversations or start a new
                      one.
                    </p>
                    <button
                      type="button"
                      on:click={() => (showNewChatModal = true)}
                      >New Chat</button
                    >
                  </div>
                {/if}
              </div>
            {/if}
          </div>
        </div>
        <!-- End chat-page-wrapper -->
      </div>
    {/snippet}
  </AuthenticatedLayout>

  <!-- New Chat Modal -->
  <NewChatModal
    isOpen={showNewChatModal}
    bind:isGroup
    bind:newChatName
    bind:userSearchQuery
    bind:userSearchResults
    bind:selectedUsers
    {currentUserId}
    on:close={() => (showNewChatModal = false)}
    on:createChat={handleCreateChat}
    on:userSearch={handleUserSearch}
    on:toggleUser={(e) => toggleUserSelect(e.detail.user)}
  />

  <!-- Add Participant Modal -->
  <AddParticipantModal
    isOpen={showAddParticipantModal}
    {selectedChat}
    bind:userSearchQuery
    bind:userSearchResults
    {currentUserId}
    on:close={() => (showAddParticipantModal = false)}
    on:userSearch={handleUserSearch}
    on:addUser={(e) => addUserToChat(e.detail.user, e.detail.chat)}
  />

  <!-- View All Participants Modal -->
  <ParticipantModal
    isOpen={showParticipantsModal}
    {selectedChat}
    {currentUserId}
    on:close={() => (showParticipantsModal = false)}
    on:removeParticipant={(e) => handleRemoveParticipant(e.detail.userId)}
    on:addParticipant={() => {
      showParticipantsModal = false;
      showAddParticipantModal = true;
    }}
  />

  <!-- Notifications -->
  <div class="notifications-container">
    {#each notifications as notification (notification.id)}
      <div class="notification {notification.type}">
        <p>{notification.message}</p>
        <button
          type="button"
          class="close-btn"
          on:click={() => closeNotification(notification.id)}
          aria-label="Close notification"
        >
          ×
        </button>
      </div>
    {/each}
  </div>
</main>

<style lang="scss">
  @import "@/styles/breakpoints.scss";

  /* Light theme variables to match other pages */
  :root {
    --x-bg-primary: #ffffff;
    --x-bg-secondary: #f8fafb;
    --x-bg-tertiary: #f0f2f5;
    --x-border-color: #e4e9f0;
    --x-text-primary: #1a1d1f;
    --x-text-secondary: #4e5d78;
    --x-accent-blue: #0066ff;
    --x-accent-blue-hover: #0052cc;
    --x-hover-bg: rgba(0, 0, 0, 0.04);
    --x-active-bg: rgba(0, 0, 0, 0.06);
    --x-message-sent: #0066ff;
    --x-message-received: #f0f2f5;
  }
  .chat-page {
    width: 100%;
    height: 100vh;
    display: flex;
    flex-direction: column;
    background-color: var(--x-bg-primary);
    color: var(--x-text-primary);
  }
  .chat-page-wrapper {
    display: flex;
    flex: 1;
    width: 100%;
    max-width: none; /* Remove any width constraints */
    margin: 0;
    padding: 0;
    overflow: hidden;
    min-height: calc(100vh - 60px); /* Account for top nav */
  }
  .page-container {
    display: flex;
    flex: 1;
    overflow: hidden;
    max-width: none; /* Remove width constraint for chat page */
    margin: 0;
    width: 100%; /* Use full available width */
    height: calc(100vh - 60px); /* Account for navigation bar */
    min-height: calc(100vh - 60px); /* Ensure minimum height */
  } /* Ensure LeftSidebar has consistent width with other pages */
  .left-sidebar-wrapper {
    width: 275px;
    flex-shrink: 0;
    min-width: 275px;
    max-width: 275px;
  }
  .chat-container {
    display: flex;
    flex: 1;
    height: 100%;
    border-top: 1px solid var(--x-border-color);
    max-width: none; /* Allow chat container to expand */
    width: 100%; /* Take full width available */
    min-height: calc(100vh - 120px); /* Ensure proper height */
    background: var(--x-bg-primary);
    overflow: hidden; /* Prevent content overflow */
  } /* Left sidebar with chat list - Optimized width for better space usage */
  .chat-sidebar {
    width: 350px;
    min-width: 350px; /* Prevent shrinking */
    max-width: 350px; /* Prevent expanding */
    border-right: 1px solid var(--x-border-color);
    display: flex;
    flex-direction: column;
    background-color: var(--x-bg-primary);
    flex-shrink: 0; /* Don't allow shrinking */
    overflow: hidden; /* Prevent any overflow */
  }
  .chat-sidebar-header {
    padding: 16px;
    border-bottom: 1px solid var(--x-border-color);
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .chat-sidebar-header h2 {
    margin: 0;
    font-size: 20px;
    font-weight: 700;
  }

  /* Header actions container */
  .header-actions {
    display: flex;
    gap: 8px;
    align-items: center;
  }

  /* Clear all conversations button */
  .clear-all-button {
    background: none;
    border: none;
    color: var(--x-text-secondary);
    width: 32px;
    height: 32px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: all 0.2s ease;
    font-size: 16px;
  }

  .clear-all-button:hover {
    background-color: rgba(220, 38, 38, 0.1);
    color: #ef4444;
  }
  .new-chat-button {
    background: var(--x-accent-blue);
    color: white;
    border: none;
    width: 36px;
    height: 36px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: background-color 0.2s ease;
    font-size: 18px;
    font-weight: 600;
  }

  .new-chat-button:hover {
    background-color: var(--x-accent-blue-hover);
  }

  .search-container {
    padding: 8px 16px;
    display: flex;
    align-items: center;
    position: relative;
    position: sticky;
    top: 0;
    z-index: 1;
    background-color: var(--x-bg-primary);
  }

  .search-container input {
    flex: 1;
    padding: 10px 16px;
    padding-right: 40px;
    background-color: var(--x-bg-tertiary);
    border: none;
    border-radius: 20px;
    font-size: 15px;
    color: var(--x-text-primary);
    outline: none;
  }

  .search-container input::placeholder {
    color: var(--x-text-secondary);
  }

  /* Clear search button */
  .clear-search-button {
    position: absolute;
    right: 24px;
    background: none;
    border: none;
    color: var(--x-text-secondary);
    width: 20px;
    height: 20px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: all 0.2s ease;
    font-size: 12px;
  }
  .clear-search-button:hover {
    background-color: var(--x-hover-bg);
    color: var(--x-text-primary);
  }

  .search-button {
    position: absolute;
    right: 24px;
    background: transparent;
    color: var(--x-text-secondary);
    border: none;
    width: 20px;
    height: 20px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: all 0.2s ease;
    font-size: 12px;
  }

  .search-button:hover {
    color: var(--x-accent-blue);
  }

  .search-hint {
    font-size: 13px;
    color: var(--x-text-secondary);
    margin-top: 4px;
  }
  .chat-list {
    flex: 1;
    overflow-y: auto;
    scrollbar-width: thin;
    scrollbar-color: var(--x-bg-tertiary) var(--x-bg-primary);
  }

  .chat-list::-webkit-scrollbar {
    width: 6px;
  }

  .chat-list::-webkit-scrollbar-track {
    background: var(--x-bg-primary);
  }

  .chat-list::-webkit-scrollbar-thumb {
    background-color: var(--x-bg-tertiary);
    border-radius: 20px;
  } /* Right side with messages - Expanded to full available width */
  .chat-content {
    flex: 1;
    display: flex;
    flex-direction: column;
    background-color: var(--x-bg-primary);
    min-width: 0; /* Allow content to shrink if needed */
    max-width: none; /* Remove any max-width restrictions */
    width: 100%; /* Use full available width */
    min-height: 0; /* Allow flexbox to manage height */
    overflow: hidden; /* Prevent scroll on container level */
  }
  .chat-header {
    padding: 16px;
    border-bottom: 1px solid var(--x-border-color);
    display: flex;
    justify-content: space-between;
    align-items: center;
    background-color: var(--x-bg-primary);
    position: sticky;
    top: 0;
    z-index: 10;
    width: 100%; /* Use full width */
    box-sizing: border-box; /* Include padding in width calculation */
  }

  .chat-header-info p {
    margin: 0;
    font-size: 14px;
    color: var(--x-text-secondary);
  }

  .participant-list {
    display: flex;
    gap: 5px;
    margin-top: 8px;
    flex-wrap: wrap;
  }

  .participant-item {
    position: relative;
    width: 30px;
    height: 30px;
  }

  .participant-img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    border-radius: 50%;
  }

  .participant-initial {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    font-size: 14px;
    font-weight: 600;
    color: var(--x-text-primary);
    display: none;
    background: var(--x-bg-secondary);
    width: 100%;
    height: 100%;
    border-radius: 50%;
    justify-content: center;
    align-items: center;
  }
  .participant-img:not([src]) + .participant-initial {
    display: flex;
  }

  .chat-header-actions {
    display: flex;
    gap: 16px;
  }

  .action-button {
    background: none;
    border: none;
    font-size: 16px;
    color: var(--x-text-secondary);
    cursor: pointer;
    padding: 6px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: background-color 0.2s ease;
    width: 36px;
    height: 36px;
  }
  .action-button:hover {
    color: var(--x-text-primary);
    background-color: var(--x-hover-bg);
  }

  /* Mobile-specific components */
  .mobile-hidden {
    display: none !important;
  }

  .mobile-chat-header {
    padding: 12px 16px;
    background-color: var(--x-bg-primary);
    border-bottom: 1px solid var(--x-border-color);
    position: sticky;
    top: 0;
    z-index: 10;
  }

  .back-button {
    display: flex;
    align-items: center;
    gap: 8px;
    background: none;
    border: none;
    color: var(--x-accent-blue);
    font-size: 16px;
    cursor: pointer;
    padding: 8px 0;
    transition: color 0.2s ease;

    &:hover {
      color: var(--x-accent-blue-hover);
    }

    svg {
      width: 20px;
      height: 20px;
    }
  }

  .mobile-welcome {
    text-align: center;
    padding: 40px 20px;

    h3 {
      font-size: 24px;
      margin-bottom: 12px;
      color: var(--x-text-primary);
    }

    p {
      color: var(--x-text-secondary);
      margin-bottom: 24px;
      line-height: 1.5;
    }
  }

  .mobile-new-chat-btn {
    background: var(--x-accent-blue);
    color: white;
    border: none;
    padding: 14px 28px;
    border-radius: 28px;
    font-size: 16px;
    font-weight: 600;
    cursor: pointer;
    transition: background-color 0.2s ease;

    &:hover {
      background-color: var(--x-accent-blue-hover);
    }
  }

  .desktop-welcome {
    text-align: center;
    padding: 40px 20px;

    h3 {
      font-size: 28px;
      margin-bottom: 12px;
      color: var(--x-text-primary);
    }

    p {
      color: var(--x-text-secondary);
      margin-bottom: 24px;
      line-height: 1.5;
    }

    button {
      background: var(--x-accent-blue);
      color: white;
      border: none;
      padding: 12px 24px;
      border-radius: 24px;
      font-size: 15px;
      font-weight: 600;
      cursor: pointer;
      transition: background-color 0.2s ease;

      &:hover {
        background-color: var(--x-accent-blue-hover);
      }
    }
  }

  .no-chat-selected {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    background-color: var(--x-bg-primary);
    padding: 20px;
  }

  /* Message Search Styles */
  .message-search-container {
    padding: 8px 16px;
    border-bottom: 1px solid var(--border-primary, #e4e9f0);
    background-color: var(--bg-primary, #ffffff);
    display: flex;
    align-items: center;
    gap: 8px;
    position: relative;
  }

  .message-search-input {
    flex: 1;
    padding: 8px 12px;
    border: 1px solid var(--border-primary, #e4e9f0);
    border-radius: 20px;
    background-color: var(--bg-secondary, #f7f9fa);
    color: var(--text-primary, #1a1d1f);
    font-size: 14px;
    outline: none;
    transition: all 0.2s ease;
  }

  .message-search-input:focus {
    border-color: var(--text-accent, #0066ff);
    background-color: var(--bg-primary, #ffffff);
  }

  .message-search-input::placeholder {
    color: var(--text-tertiary, #77808f);
  }

  .clear-message-search {
    background: none;
    border: none;
    color: var(--text-secondary, #657786);
    cursor: pointer;
    padding: 4px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    height: 24px;
    transition: all 0.2s ease;
  }

  .clear-message-search:hover {
    background-color: var(--hover-bg, #f7f9fa);
    color: var(--text-primary, #1a1d1f);
  }

  .search-icon {
    color: var(--text-tertiary, #77808f);
    font-size: 14px;
  }

  .search-results-count {
    font-size: 12px;
    color: var(--text-secondary, #657786);
    white-space: nowrap;
  }
  .messages-container {
    flex: 1;
    overflow-y: auto;
    padding: 20px;
    display: flex;
    flex-direction: column;
    gap: 15px;
    background-color: var(--x-bg-primary);
    scrollbar-width: thin;
    scrollbar-color: var(--x-border-color) transparent;
    width: 100%; /* Use full available width */
    max-width: none; /* Remove any width restrictions */
    box-sizing: border-box; /* Include padding in width calculation */
    min-height: 0; /* Allow shrinking when needed */
  }

  .messages-container::-webkit-scrollbar {
    width: 4px;
  }

  .messages-container::-webkit-scrollbar-track {
    background: transparent;
  }

  .messages-container::-webkit-scrollbar-thumb {
    background-color: var(--x-border-color);
    border-radius: 20px;
  }

  /* Empty states */
  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    height: 200px;
    text-align: center;
    color: var(--x-text-secondary);
    padding: 30px 20px;
  }

  .empty-state p {
    font-size: 15px;
    margin-bottom: 20px;
  }

  .empty-state button {
    margin-top: 15px;
    background: var(--x-accent-blue);
    color: white;
    border: none;
    padding: 10px 20px;
    border-radius: 9999px;
    cursor: pointer;
    font-weight: 600;
    font-size: 15px;
    transition: background-color 0.2s;
  }

  .empty-state button:hover {
    background-color: var(--x-accent-blue-hover);
  }
  .empty-chat {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    background-color: var(--x-bg-primary);
    padding: 20px;
  }

  .empty-chat-content {
    text-align: center;
    max-width: 340px;
  }

  .empty-chat-content h2 {
    margin-top: 0;
    font-size: 31px;
    margin-bottom: 8px;
    font-weight: 700;
    color: var(--x-text-primary);
  }

  .empty-chat-content p {
    color: var(--x-text-secondary);
    font-size: 15px;
    line-height: 1.5;
    margin-bottom: 28px;
  }

  .empty-chat-content button {
    margin-top: 20px;
    background: var(--x-accent-blue);
    color: white;
    border: none;
    padding: 10px 20px;
    border-radius: 9999px;
    cursor: pointer;
    font-size: 15px;
    font-weight: 600;
    transition: background-color 0.2s;
  }

  .empty-chat-content button:hover {
    background-color: var(--x-accent-blue-hover);
  }

  .empty-messages {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    height: 100%;
    text-align: center;
    color: var(--text-secondary, #657786);
  }
  /* Modal form styles */
  .modal-form {
    display: flex;
    flex-direction: column;
    gap: 15px;
  }

  .form-group {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .radio-group {
    display: flex;
    gap: 20px;
    margin-top: 8px;
  }
  .user-search-results {
    display: flex;
    flex-direction: column;
    gap: 8px;
    max-height: 300px;
    overflow-y: auto;
    margin-bottom: 10px;
    scrollbar-width: thin;
    scrollbar-color: var(--x-border-color) transparent;
  }

  .user-search-results::-webkit-scrollbar {
    width: 4px;
  }

  .user-search-results::-webkit-scrollbar-track {
    background: transparent;
  }

  .user-search-results::-webkit-scrollbar-thumb {
    background-color: var(--x-border-color);
    border-radius: 20px;
  }
  .user-item {
    padding: 12px 16px;
    border: 1px solid var(--x-border-color);
    border-radius: 12px;
    cursor: pointer;
    display: flex;
    align-items: center;
    gap: 12px;
    transition: all 0.2s ease;
    position: relative;
    background-color: var(--x-bg-primary);
  }

  .user-item:hover {
    background-color: var(--x-hover-bg);
    border-color: var(--x-accent-blue);
    transform: translateY(-1px);
  }

  .user-item.selected {
    background-color: var(--x-accent-blue);
    color: white;
    border-color: var(--x-accent-blue);
  }

  .user-item.disabled {
    opacity: 0.5;
    cursor: not-allowed;
    pointer-events: none;
    background-color: var(--x-bg-tertiary);
  }

  .selected-indicator {
    position: absolute;
    right: 10px;
    width: 20px;
    height: 20px;
    border-radius: 50%;
    background-color: white;
    color: var(--primary-color, #1da1f2);
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: bold;
  }

  .selected-users-counter {
    background-color: rgba(29, 161, 242, 0.1);
    padding: 8px 12px;
    border-radius: 4px;
    margin-bottom: 10px;
    display: flex;
    align-items: center;
    font-size: 14px;
  }

  .counter-number {
    font-weight: bold;
    margin: 0 4px;
    color: var(--primary-color, #1da1f2);
  }

  .counter-info {
    margin-left: auto;
    font-size: 12px;
    opacity: 0.7;
  }

  .selection-hint {
    font-size: 12px;
    opacity: 0.7;
    margin-left: 4px;
    font-weight: normal;
  }

  .user-item-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    overflow: hidden;
    flex-shrink: 0;
  }

  .user-item-info {
    flex: 1;
    overflow: hidden;
  }

  .user-name {
    font-weight: 500;
    margin: 0 0 2px 0;
  }

  .user-email,
  .user-username {
    font-size: 12px;
    margin: 0;
    color: inherit;
    opacity: 0.8;
  }
  .user-item.participant {
    opacity: 0.7;
    cursor: default;
    position: relative;
  }
  .already-member {
    font-size: 11px;
    color: var(--x-text-tertiary);
    position: absolute;
    right: 10px;
    background: var(--x-bg-tertiary);
    padding: 2px 8px;
    border-radius: 10px;
  }

  .search-prompt {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 30px 0;
    color: var(--x-text-secondary);
  }

  .search-prompt i {
    font-size: 24px;
    margin-bottom: 10px;
    opacity: 0.5;
  }

  .search-prompt p {
    margin: 0;
    text-align: center;
  }

  .no-results {
    padding: 15px;
    text-align: center;
    color: var(--text-secondary, #657786);
  }

  .modal-actions {
    display: flex;
    justify-content: flex-end;
    gap: 10px;
    margin-top: 10px;
  }

  .cancel-button {
    background: none;
    border: 1px solid var(--border-color, #eaeaea);
    padding: 8px 16px;
    border-radius: 20px;
    cursor: pointer;
  }
  .confirm-button {
    background: var(--primary-color, #1da1f2);
    color: white;
    border: none;
    padding: 8px 16px;
    border-radius: 20px;
    cursor: pointer;
  }

  /* Notifications */
  .notifications-container {
    position: fixed;
    top: 80px;
    right: 20px;
    z-index: 1000;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .notification {
    padding: 12px 16px;
    border-radius: 8px;
    color: white;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    font-size: 14px;
    transition: opacity 0.3s ease;
  }

  .notification.success {
    background-color: #10b981;
  }

  .notification.error {
    background-color: #ef4444;
  }

  .notification.info {
    background-color: #1d9bf0;
  }

  .close-btn {
    background: none;
    border: none;
    color: white;
    cursor: pointer;
    font-size: 16px;
  } /* Responsive Design */
  /* Mobile: Single column layout, stack chat list and content */
  @include mobile {
    .page-container {
      max-width: 100%;
      padding: 0;
    }

    .chat-container {
      flex-direction: row; /* Keep side-by-side for mobile navigation */
    }

    .chat-sidebar {
      width: 100%;
      border-right: none;
      border-bottom: 1px solid var(--x-border-color);
      min-height: 100vh;

      &.mobile-hidden {
        display: none;
      }
    }

    .chat-content {
      width: 100%;
      min-height: 100vh;

      &.mobile-hidden {
        display: none;
      }
    }

    .chat-sidebar-header {
      padding: 12px 16px;
    }

    .chat-sidebar-header h2 {
      font-size: 18px;
    }

    .search-container {
      padding: 8px 12px;
    }

    .search-container input {
      padding: 8px 12px;
      padding-right: 36px;
      font-size: 14px;
    }

    .new-chat-button {
      width: 32px;
      height: 32px;
      font-size: 16px;
    }

    .clear-all-button {
      width: 28px;
      height: 28px;
      font-size: 14px;
    }

    .chat-header {
      padding: 12px 16px;
    }
    .messages-container {
      padding: 12px;
      gap: 8px;
    }

    .message-search-container {
      padding: 8px 12px;
    }

    .message-search-input {
      font-size: 14px;
      padding: 6px 10px;
    }

    .notifications-container {
      top: 60px;
      right: 12px;
      left: 12px;
    }

    .notification {
      font-size: 13px;
      padding: 10px 14px;
    }
  }
  /* Tablet: Maintain desktop layout but optimize spacing */
  @include tablet {
    .page-container {
      max-width: none; /* Remove width restriction for tablets too */
      padding: 0;
    }
    .left-sidebar-wrapper {
      width: 70px; /* Collapsed sidebar */
    }

    .chat-sidebar {
      width: 280px; /* Narrower chat list on tablets */
    }

    .chat-sidebar-header {
      padding: 14px;
    }

    .search-container {
      padding: 6px 12px;
    }
    .messages-container {
      padding: 16px;
      gap: 12px;
    }

    .chat-content {
      /* Ensure chat content uses remaining space effectively */
      flex: 1;
      min-width: 400px;
    }

    .new-chat-button {
      width: 34px;
      height: 34px;
    }

    .clear-all-button {
      width: 30px;
      height: 30px;
    }
  }
  @include desktop {
    .page-container {
      max-width: none; /* Remove any max-width restriction */
    }
    .left-sidebar-wrapper {
      width: 275px;
    }

    .chat-sidebar {
      width: 350px; /* Slightly reduced for more chat content space */
    }

    .mobile-chat-header {
      display: none;
    }

    .mobile-hidden {
      display: flex !important;
    }

    .chat-content {
      /* Maximize available width for chat content on desktop */
      flex: 1;
      min-width: 600px; /* Ensure minimum readable width */
    }
  }

  .participants-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
    gap: 16px;
    padding: 4px;
  }
  .participant-card {
    background-color: var(--x-bg-tertiary);
    border-radius: 12px;
    padding: 16px 12px;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 8px;
    transition: all 0.2s;
    position: relative;
    min-height: 100px;
    border: 1px solid var(--x-border-color);
  }

  .participant-card:hover {
    background-color: var(--x-hover-bg);
    border-color: var(--x-accent-blue);
    transform: translateY(-2px);
  }

  .participant-status {
    font-size: 12px;
    color: var(--x-text-secondary);
    text-align: center;
  }

  .you-badge {
    background-color: rgba(29, 155, 240, 0.1);
    color: var(--primary-color, #1da1f2);
    padding: 2px 6px;
    border-radius: 12px;
    font-size: 12px;
    font-weight: 500;
  }

  .admin-badge {
    background-color: rgba(76, 175, 80, 0.1);
    color: #4caf50;
    padding: 2px 6px;
    border-radius: 12px;
    font-size: 12px;
    font-weight: 500;
  }

  .member-badge {
    background-color: rgba(255, 193, 7, 0.1);
    color: #ff9800;
    padding: 2px 6px;
    border-radius: 12px;
    font-size: 12px;
    font-weight: 500;
  }
  .participant-avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    overflow: hidden;
    flex-shrink: 0;
    position: relative;
    border: 2px solid var(--x-border-color);
    transition: border-color 0.2s;
  }

  .participant-actions {
    position: absolute;
    top: 8px;
    right: 8px;
    opacity: 0;
    transition: opacity 0.2s;
  }
</style>

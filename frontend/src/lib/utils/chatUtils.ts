import type { Chat } from "../../services/chatApi";

export function getChatDisplayName(chat: Chat, currentUserId: string): string {
  if (chat.is_group) {
    return chat.name;
  }

  if (chat.participants && chat.participants.length >= 2) {
    const otherParticipant = chat.participants.find(
      (participant) => participant.user_id !== currentUserId
    );

    if (otherParticipant && otherParticipant.username) {
      return otherParticipant.username;
    }
  }

  return chat.name;
}

export function getChatAvatarLetter(chat: Chat, currentUserId: string): string {
  const displayName = getChatDisplayName(chat, currentUserId);
  return displayName.charAt(0).toUpperCase();
}

export function getChatProfilePicture(
  chat: Chat,
  currentUserId: string
): string | null {
  if (chat.is_group) {
    return null;
  }

  if (chat.participants && chat.participants.length >= 2) {
    const otherParticipant = chat.participants.find(
      (participant) => participant.user_id !== currentUserId
    );

    if (otherParticipant && otherParticipant.profile_picture) {
      return otherParticipant.profile_picture;
    }
  }

  return null;
}

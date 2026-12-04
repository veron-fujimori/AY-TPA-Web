import { writable } from "svelte/store";
import type { ThreadData } from "@/lib/types/thread";

export const isCreateThreadModalOpen = writable<boolean>(false);

export const isReplyModalOpen = writable<boolean>(false);
export const replyModalTargetThread = writable<ThreadData | null>(null);
export const isSendThreadModalOpen = writable<boolean>(false);
export const sendThreadModalTarget = writable<ThreadData | null>(null);


export const isPreviewModalOpen = writable(false);
export const previewModalImage = writable<string | null>(null);


export const isMobileMenuOpen = writable(false);
export const isDarkMode = writable(false);

export function openImagePreview(imageUrl: string) {
  previewModalImage.set(imageUrl);
  isPreviewModalOpen.set(true);
}


export function resetUIState() {
  isPreviewModalOpen.set(false);
  previewModalImage.set(null);
  isMobileMenuOpen.set(false);
}

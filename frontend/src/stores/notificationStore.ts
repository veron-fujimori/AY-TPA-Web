import { writable } from "svelte/store";

export interface Notification {
  id: number;
  type: "success" | "error" | "info" | "warning";
  message: string;
  duration?: number;
}

const { subscribe, update } = writable<Notification[]>([]);

let nextId = 0;

function addNotification(
  message: string,
  type: Notification["type"] = "info",
  duration: number = 4000
) {
  const id = nextId++;
  const newNotification: Notification = { id, type, message, duration };

  update((notifications) => [...notifications, newNotification]);

  if (duration > 0) {
    setTimeout(() => {
      removeNotification(id);
    }, duration);
  }
}

function removeNotification(id: number) {
  update((notifications) => notifications.filter((n) => n.id !== id));
}

export const notificationStore = {
  subscribe,
  add: addNotification,
  remove: removeNotification,
  success: (message: string, duration?: number) =>
    addNotification(message, "success", duration),
  error: (message: string, duration?: number) =>
    addNotification(message, "error", duration ?? 6000),
  info: (message: string, duration?: number) =>
    addNotification(message, "info", duration),
  warning: (message: string, duration?: number) =>
    addNotification(message, "warning", duration),
};

import axios from "axios";
import { getTokens } from "../lib/utils/auth";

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

export interface Category {
  id: string;
  name: string;
  description?: string;
  color?: string;
  threadCount?: number;
  createdAt: string;
}

export async function getCategories(): Promise<Category[]> {
  try {
    console.log("🔍 Fetching categories from API...");
    const response = await api.get("/categories");
    console.log("📦 Categories response received:", response);
    console.log("📊 Response data:", response.data);
    console.log("📋 Response data type:", typeof response.data);

    // Backend returns nested structure: { data: { data: [...], status: "success" } }
    if (
      response.data &&
      response.data.data &&
      Array.isArray(response.data.data)
    ) {
      console.log("✅ Using nested response.data.data");
      console.log("📏 Categories count:", response.data.data.length);
      return response.data.data;
    } else if (Array.isArray(response.data)) {
      console.log("✅ Using direct array response");
      return response.data;
    } else {
      console.log("⚠️ No valid data found, returning empty array");
      console.log("🔍 Available keys:", Object.keys(response.data || {}));
      // If no valid data, return empty array
      return [];
    }
  } catch (error) {
    console.error("❌ Error fetching categories:", error);
    throw new Error("Failed to fetch categories");
  }
}

import { createClient } from "@supabase/supabase-js";

const url = import.meta.env.VITE_SUPABASE_URL;
const publishableKey = import.meta.env.VITE_SUPABASE_PUBLISHABLE_KEY;
const client = url && publishableKey ? createClient(url, publishableKey) : null;

export function getSupabaseClient() {
  if (!client) {
    throw new Error("Configure Supabase in frontend/.env.local to enable uploads.");
  }
  return client;
}

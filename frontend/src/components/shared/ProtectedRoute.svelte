<script lang="ts">
  import { onMount, tick } from "svelte";
  import { navigate, useLocation } from "svelte-routing";
  import { checkAuthSession } from "@/lib/utils/auth";
  export let params: Record<string, string> = {};

  let isLoading = true;
  let isAllowed = false;
  let errorLoading = "";
  let authChecked = false;
  const location = useLocation();

  async function verifyAuth() {
    try {
      const authStatus = await checkAuthSession();
      if (!authStatus) {
        navigate("/login", {
          replace: true,
          state: { intendedPath: $location.pathname },
        });
        return;
      }
      isAllowed = true;
    } catch {
      errorLoading = "Gagal memverifikasi sesi.";
    } finally {
      await tick();
      isLoading = false;
      authChecked = true;
    }
  }

  onMount(() => {
    verifyAuth();
  });
</script>

{#if isLoading}
  <div>Memeriksa sesi...</div>
{:else if errorLoading}
  <div>Error: {errorLoading}</div>
{:else if isAllowed}
  <slot {params}></slot>
{:else if authChecked && !isAllowed}
  <div>Mengalihkan ke login...</div>
{:else}
  <p>Tidak terdefinisi.</p>
{/if}

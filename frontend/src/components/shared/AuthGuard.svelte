<script lang="ts">
  import AuthGuard from "./AuthGuard.svelte";
  import { logoutUser } from "../../lib/utils/auth";

  let isLoading = true;
  let isAllowed = false;

  function handleLoading(event: CustomEvent<boolean>) {
    isLoading = event.detail;
  }

  function handleAllowed(event: CustomEvent<boolean>) {
    isAllowed = event.detail;
  }

  const message = "Konten Halaman Beranda";
</script>

<AuthGuard on:loading={handleLoading} on:allowed={handleAllowed} />

{#if isLoading}
  <div>Memverifikasi sesi...</div>
{:else if isAllowed}
  <div class="home-container">
    <h1>Selamat Datang!</h1>
    <p>{message}</p>
    <button type="button" on:click={logoutUser}>Logout</button>
  </div>
{:else}
  <div>Akses ditolak atau sedang dialihkan...</div>
{/if}

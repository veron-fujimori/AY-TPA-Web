<script>
  import AuthenticatedLayout from "@/components/shared/AuthenticatedLayout.svelte";
</script>

<svelte:head>
  <title>Pengaturan</title>
</svelte:head>

<AuthenticatedLayout>
  <div class="settings-page">
    <div class="welcome-container">
      <h1>Welcome to Settings Page</h1>
    </div>
  </div>
</AuthenticatedLayout>

<style lang="scss">
  .settings-page {
    padding: 2rem;
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .welcome-container {
    text-align: center;
    background: white;
    padding: 3rem;
    border-radius: 12px;
    box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
    max-width: 500px;
    width: 100%;
  }

  h1 {
    color: #1f2937;
    font-size: 2rem;
    margin-bottom: 1rem;
    font-weight: 600;
  }
</style>

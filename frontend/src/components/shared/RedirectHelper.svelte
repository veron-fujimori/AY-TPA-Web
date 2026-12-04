<script>
  import { onMount } from "svelte";
  import { navigate } from "svelte-routing";

  export let to = "/";
  export let message = "Redirecting...";
  onMount(() => {
    setTimeout(() => {
      navigate(to, { replace: true });
    }, 100);
  });
</script>

<div class="redirect-message">
  {message}
</div>

<style>
  .redirect-message {
    padding: 20px;
    text-align: center;
    color: #666;
  }
</style>

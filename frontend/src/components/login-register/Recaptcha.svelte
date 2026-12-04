<script lang="ts">
  import { onMount, onDestroy, createEventDispatcher } from "svelte";

  export let siteKey: string;
  let recaptchaVerified = false;
  const dispatch = createEventDispatcher();

  onMount(() => {
    const script = document.createElement("script");
    script.src = "https://www.google.com/recaptcha/api.js?render=explicit";
    script.async = true;
    document.head.appendChild(script);

    script.onload = () => {
      window.grecaptcha.ready(() => {
        window.grecaptcha.render("recaptcha-container", {
          sitekey: siteKey,
          callback: (response: string) => {
            recaptchaVerified = true;
            dispatch("verified", { success: true });
          },
        });
      });
    };

    return () => {
      document.head.removeChild(script);
    };
  });

  onDestroy(() => {
    recaptchaVerified = false;
  });
</script>

<div id="recaptcha-container"></div>

<style>
  #recaptcha-container {
    margin-top: 1rem;
  }
</style>

<script lang="ts">
  import { navigate } from "svelte-routing";
  import { onMount } from "svelte";
  import logo from "@/assets/AY-logo.jpg";
  import { redirectIfLoggedIn } from "@/lib/utils/routeGuard";
  import ThemeToggle from "@/components/ui/ThemeToggle.svelte";

  let isAllowedToView = false;

  onMount(() => {
    isAllowedToView = redirectIfLoggedIn();
  });

  function goToRegister() {
    navigate("/register");
  }

  function goToLogin() {
    navigate("/login");
  }
</script>

<svelte:head>
  <title>Ko AY</title>
</svelte:head>

{#if isAllowedToView}
  <main class="landing-page">
    <!-- Theme Toggle in top-right corner -->
    <div class="theme-toggle-container">
      <ThemeToggle />
    </div>

    <div class="landing-container">
      <div class="left-section">
        <img src={logo} alt="Logo AY.com" class="logo" />
      </div>

      <div class="right-section">
        <h1 class="title">It's Trending Now!</h1>
        <p class="subtitle mb-4">Join AY.com today</p>

        <div class="action-buttons">
          <button
            on:click={goToRegister}
            class="primary-btn register-btn"
            aria-label="Create Account"
            type="button"
          >
            Create Account
          </button>

          <p class="signin-prompt">Already have an account?</p>
          <button
            on:click={goToLogin}
            class="secondary-btn login-btn"
            aria-label="Sign In"
            type="button"
          >
            Sign In
          </button>
        </div>
        <p class="terms">
          By signing up, you agree to our <a href="#">Terms of Service</a> and
          <a href="#">Privacy Policy</a>, including
          <a href="#">Cookie Usage</a>.
        </p>
      </div>
    </div>
  </main>
{/if}

<style lang="scss">
  @import "../../styles/breakpoints.scss";

  .landing-page {
    display: flex;
    min-height: 100vh;
    align-items: center;
    justify-content: center;
    padding: 1rem;
    background: var(--bg-primary);
    position: relative;
  }

  .landing-container {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 100%;
    max-width: 1100px;
    flex-direction: column;
    gap: 2rem;
    @include tablet-and-desktop {
      flex-direction: row;
      gap: 3rem;
    }
  }

  .left-section,
  .right-section {
    flex: 1;
    display: flex;
    justify-content: center;
    align-items: center;
  }

  .left-section {
    width: 100%;
    max-width: 400px;
    justify-content: center;
    @include tablet-and-desktop {
      max-width: 50%;
    }
  }

  .logo {
    width: 100%;
    max-width: 250px;
    height: auto;
    border-radius: var(--border-radius-medium);
    @include tablet-and-desktop {
      max-width: 300px;
    }

    @include desktop-only {
      max-width: 350px;
    }
  }

  .right-section {
    width: 100%;
    max-width: 500px;
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    padding: 0 1rem;
    @include tablet-and-desktop {
      max-width: 50%;
      align-items: flex-start;
      text-align: left;
      padding-left: 2rem;
      padding-right: 0;
    }
  }
  .title {
    font-size: 2.2rem;
    font-weight: 700;
    margin-bottom: 1rem;
    line-height: 1.1;
    color: var(--text-primary);

    @include tablet-and-desktop {
      font-size: 3.2rem;
    }

    @include desktop-only {
      font-size: 4rem;
    }
  }
  .subtitle {
    font-size: 1.2rem;
    font-weight: 600;
    margin-bottom: 2rem;
    color: var(--text-secondary);

    @include tablet-and-desktop {
      font-size: 1.6rem;
      margin-bottom: 2.5rem;
    }

    @include desktop-only {
      font-size: 1.9rem;
    }
  }

  .action-buttons {
    display: flex;
    flex-direction: column;
    gap: 1rem;
    margin-bottom: 2rem;
    width: 100%;
    max-width: 280px;
    @include tablet-and-desktop {
      max-width: 300px;
    }
    .register-btn {
      padding: 0.9rem 1.5rem;
      font-size: 1rem;
      font-weight: 600;
      border-radius: 50px;

      @include tablet-and-desktop {
        padding: 1rem 2rem;
        font-size: 1.1rem;
      }
    }
    .login-btn {
      padding: 0.9rem 1.5rem;
      font-size: 1rem;
      font-weight: 600;
      border-radius: 50px;
      color: var(--text-accent);
      border-color: var(--text-accent);

      @include tablet-and-desktop {
        padding: 1rem 2rem;
        font-size: 1.1rem;
      }

      &:hover:not(:disabled) {
        background-color: rgba(29, 161, 242, 0.1);
      }
    }
  }

  .signin-prompt {
    font-size: 1rem;
    font-weight: 600;
    margin-top: 1.5rem;
    margin-bottom: 0.5rem;
    color: var(--text-primary);
    @include tablet-and-desktop {
      font-size: 1.1rem;
    }
  }

  .terms {
    font-size: 0.7rem;
    color: var(--text-secondary);
    line-height: 1.4;
    max-width: 350px;
    @include tablet-and-desktop {
      font-size: 0.75rem;
      max-width: 400px;
    }

    a {
      color: var(--text-accent);

      &:hover {
        text-decoration: underline;
      }
    }
  }
  // Mobile specific adjustments
  @include mobile {
    .landing-page {
      padding: 0.5rem;
    }

    .landing-container {
      gap: 1.5rem;
    }

    .right-section {
      padding: 0 0.5rem;
    }

    .title {
      font-size: 2rem;
    }

    .subtitle {
      font-size: 1.1rem;
      margin-bottom: 1.5rem;
    }

    .action-buttons {
      max-width: 100%;
      padding: 0 1rem;
    }

    .terms {
      font-size: 0.65rem;
      padding: 0 1rem;
    }
  }

  .theme-toggle-container {
    position: absolute;
    top: 1rem;
    right: 1rem;
    z-index: 10;
  }
</style>

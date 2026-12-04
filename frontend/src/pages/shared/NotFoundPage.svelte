<script>
  import { navigate } from "svelte-routing";

  function goToHome() {
    navigate("/");
  }
</script>

<div>
  <h1>404 - Page Not Found</h1>
  <button type="button" on:click={goToHome}>Back to Home Page</button>
</div>

<style>
  div {
    text-align: center;
    margin-top: 50px;
  }
  button {
    background-color: #020702;
    border: none;
    color: white;
    padding: 10px 20px;
    text-align: center;
    text-decoration: none;
    display: inline-block;
    font-size: 16px;
    margin: 4px 2px;
    cursor: pointer;
    border-radius: 4px;
  }
</style>

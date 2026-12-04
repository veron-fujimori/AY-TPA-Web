<script lang="ts">
  import { createEventDispatcher } from "svelte";

  export let accept = "image/*";
  export let maxSize = 5 * 1024 * 1024;
  export let buttonText = "Upload File";
  export let buttonClass = "";
  export let disabled = false;

  const dispatch = createEventDispatcher();
  let fileInput: HTMLInputElement;
  let error = "";

  function handleFileChange(event: Event) {
    const target = event.target as HTMLInputElement;
    const file = target.files?.[0];
    error = "";

    if (!file) return;


    if (file.size > maxSize) {
      error = `File size exceeds the maximum allowed (${formatFileSize(maxSize)})`;
      fileInput.value = "";
      return;
    }


    if (accept && !isFileTypeAccepted(file, accept)) {
      error = `Invalid file type. Accepted formats: ${formatAcceptTypes(accept)}`;
      fileInput.value = "";
      return;
    }

    dispatch("fileSelected", { file });
  }

  function isFileTypeAccepted(file: File, acceptString: string): boolean {
    if (acceptString === "*" || acceptString === "*/*") return true;

    const fileType = file.type;
    const fileName = file.name;
    const fileExtension = "." + fileName.split(".").pop()?.toLowerCase();

    const acceptTypes = acceptString.split(",").map(type => type.trim().toLowerCase());

    return acceptTypes.some(type => {

      if (type.endsWith("/*")) {
        const category = type.split("/")[0];
        return fileType.startsWith(category + "/");
      }


      if (type.includes("/")) {
        return fileType === type;
      }


      if (type.startsWith(".")) {
        return fileExtension === type;
      }

      return false;
    });
  }

  function formatFileSize(bytes: number): string {
    if (bytes < 1024) return bytes + " B";
    if (bytes < 1048576) return (bytes / 1024).toFixed(1) + " KB";
    return (bytes / 1048576).toFixed(1) + " MB";
  }

  function formatAcceptTypes(acceptString: string): string {
    const types = acceptString.split(",").map(type => {
      type = type.trim();


      if (type.includes("/")) {
        if (type.endsWith("/*")) {
          return type.split("/")[0].toUpperCase() + " files";
        }
        return "." + type.split("/")[1];
      }


      return type;
    });

    return types.join(", ");
  }
    function handleButtonClick(event) {

    event.stopPropagation();

    if (!disabled) {
      fileInput.click();
    }
  }
</script>

<div class="file-uploader">
  <input
    type="file"
    bind:this={fileInput}
    {accept}
    on:change={handleFileChange}
    class="file-input"
  />
  <button
    type="button"
    class="upload-button {buttonClass}"
    on:click={handleButtonClick}
    {disabled}
  >
    {buttonText}
  </button>

  {#if error}
    <div class="error-message">{error}</div>
  {/if}
</div>

<style>
  .file-uploader {
    position: relative;
    display: inline-block;
  }

  .file-input {
    position: absolute;
    width: 0.1px;
    height: 0.1px;
    opacity: 0;
    overflow: hidden;
    z-index: -1;
  }

  .upload-button {
    display: inline-block;
    padding: 8px 16px;
    background-color: rgba(29, 161, 242, 0.8);
    color: white;
    border: none;
    border-radius: 20px;
    cursor: pointer;
    font-size: 14px;
    font-weight: 600;
    transition: background-color 0.2s;
  }

  .upload-button:hover:not(:disabled) {
    background-color: rgba(29, 161, 242, 1);
  }

  .upload-button:disabled {
    background-color: rgba(0, 0, 0, 0.3);
    cursor: not-allowed;
  }

  .error-message {
    color: #e0245e;
    font-size: 12px;
    margin-top: 4px;
  }
</style>

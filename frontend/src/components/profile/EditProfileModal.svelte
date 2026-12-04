<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import { notificationStore } from "@/stores/notificationStore";
  import { updateUserProfile } from "@/services/profileApi";
  import Modal from "@/components/shared/Modal.svelte";
  import FileUploader from "@/components/shared/FileUploader.svelte";
  import { uploadFile } from "@/lib/utils/uploadFile";
  import { isPreviewModalOpen, previewModalImage } from "@/stores/uiStore";
  import ImagePreviewModal from "@/components/shared/ImagePreviewModal.svelte";

  interface User {
    name?: string;
    username?: string;
    email?: string;
    gender?: string;
    bio?: string;
    dateOfBirth?: string;
    profilePicture?: string;
    bannerImage?: string;
  }

  interface FormErrors {
    name?: string;
    username?: string;
    email?: string;
    password?: string;
    confirmPassword?: string;
    dateOfBirth?: string;
  }

  export let user: User;
  export let isOpen = false;

  const dispatch = createEventDispatcher();

  let formData = {
    name: "",
    username: "",
    email: "",
    password: "",
    confirmPassword: "",
    gender: "",
    bio: "",
    dateOfBirth: "",
    profilePicture: null,
    profilePictureUrl: null,
    bannerImage: null,
    bannerImageUrl: null,
  };

  let profilePicturePreview = null;
  let bannerImagePreview = null;
  let isSubmitting = false;
  let isUploadingProfile = false;
  let isUploadingBanner = false;
  let errors = {};

  $: if (user && isOpen) {
    resetForm();
  }

  function resetForm() {
    formData = {
      name: user.name || "",
      username: user.username || "",
      email: user.email || "",
      password: "",
      confirmPassword: "",
      gender: user.gender || "",
      bio: user.bio || "",
      dateOfBirth: user.dateOfBirth
        ? new Date(user.dateOfBirth).toISOString().split("T")[0]
        : "",
      profilePicture: null,
      profilePictureUrl: user.profilePicture || null,
      bannerImage: null,
      bannerImageUrl: user.bannerImage || null,
    };

    profilePicturePreview = user.profilePicture || null;
    bannerImagePreview = user.bannerImage || null;
    errors = {};
  }

  $: isUploading = isUploadingProfile || isUploadingBanner;

  async function handleProfilePicChange(event) {
    const file = event.detail.file;
    if (!file) return;

    try {
      const reader = new FileReader();
      reader.onload = (e) => {
        profilePicturePreview = e.target.result;
      };
      reader.readAsDataURL(file);

      isUploadingProfile = true;
      const uploadedUrl = await uploadFile(file, "profiles");

      if (uploadedUrl) {
        formData.profilePictureUrl = uploadedUrl;
        profilePicturePreview = uploadedUrl;
        notificationStore.success("Profile picture uploaded successfully");
      } else {
        throw new Error("Failed to upload profile picture");
      }
    } catch (error) {
      notificationStore.error(
        "Failed to upload profile picture: " + error.message
      );

      profilePicturePreview = user.profilePicture || null;
    } finally {
      isUploadingProfile = false;
    }
  }

  async function handleBannerChange(event) {
    const file = event.detail.file;
    if (!file) return;

    try {
      const reader = new FileReader();
      reader.onload = (e) => {
        bannerImagePreview = e.target.result;
      };
      reader.readAsDataURL(file);

      isUploadingBanner = true;
      const uploadedUrl = await uploadFile(file, "banners");

      if (uploadedUrl) {
        formData.bannerImageUrl = uploadedUrl;
        bannerImagePreview = uploadedUrl;
        notificationStore.success("Banner image uploaded successfully");
      } else {
        throw new Error("Failed to upload banner image");
      }
    } catch (error) {
      notificationStore.error(
        "Failed to upload banner image: " + error.message
      );

      bannerImagePreview = user.bannerImage || null;
    } finally {
      isUploadingBanner = false;
    }
  }

  function validateForm() {
    const newErrors = {};

    if (!formData.name.trim()) {
      newErrors.name = "Name is required";
    }

    if (!formData.username.trim()) {
      newErrors.username = "Username is required";
    } else if (!/^[a-zA-Z0-9_]{3,20}$/.test(formData.username)) {
      newErrors.username =
        "Username must be 3-20 characters and contain only letters, numbers, and underscore";
    }

    if (!formData.email.trim()) {
      newErrors.email = "Email is required";
    } else if (!/\S+@\S+\.\S+/.test(formData.email)) {
      newErrors.email = "Invalid email format";
    }

    if (formData.password && formData.password.length < 8) {
      newErrors.password = "Password must be at least 8 characters";
    }

    if (formData.password && formData.password !== formData.confirmPassword) {
      newErrors.confirmPassword = "Passwords do not match";
    }

    if (formData.dateOfBirth) {
      const dob = new Date(formData.dateOfBirth);
      const now = new Date();
      const minAge = new Date();
      minAge.setFullYear(now.getFullYear() - 13);

      if (dob > now) {
        newErrors.dateOfBirth = "Birth date cannot be in the future";
      } else if (dob > minAge) {
        newErrors.dateOfBirth = "You must be at least 13 years old";
      }
    }

    errors = newErrors;
    return Object.keys(newErrors).length === 0;
  }

  async function handleSubmit() {
    if (!validateForm() || isSubmitting || isUploading) return;

    isSubmitting = true;

    try {
      const userData = {
        name: formData.name,
        username: formData.username,
        email: formData.email,
        bio: formData.bio || "",
        gender: formData.gender || "",
        ...(formData.dateOfBirth && { dateOfBirth: formData.dateOfBirth }),
        ...(formData.password && { password: formData.password }),
        ...(formData.profilePictureUrl && {
          profilePicture: formData.profilePictureUrl,
        }),
        ...(formData.bannerImageUrl && {
          bannerImage: formData.bannerImageUrl,
        }),
      };

      const response = await updateUserProfile(userData);

      if (response.status === "success") {
        dispatch("update", response);
        notificationStore.success("Profile updated successfully");

        setTimeout(() => {
          dispatch("close");
        }, 500);
      } else {
        throw new Error(response.error || "Failed to update profile");
      }
    } catch (error) {
      notificationStore.error(error.message || "Failed to update profile");
    } finally {
      isSubmitting = false;
    }
  }

  function handleClose() {
    if (isUploading || isSubmitting) {
      notificationStore.warning(
        "Please wait for the current operation to complete"
      );
      return;
    }

    dispatch("close");
  }

  function showProfilePicPreview() {
    if (profilePicturePreview) {
      previewModalImage.set(profilePicturePreview);
      isPreviewModalOpen.set(true);
      currentImageType = "profile";
    }
  }

  function showBannerPreview() {
    if (bannerImagePreview) {
      previewModalImage.set(bannerImagePreview);
      isPreviewModalOpen.set(true);
      currentImageType = "banner";
    }
  }

  let currentImageType: "profile" | "banner" = "profile";

  function handleImageUploaded(event) {
    const { imageUrl, imageType } = event.detail;

    if (imageType === "profile") {
      formData.profilePictureUrl = imageUrl;
      profilePicturePreview = imageUrl;
    } else if (imageType === "banner") {
      formData.bannerImageUrl = imageUrl;
      bannerImagePreview = imageUrl;
    }
  }
</script>

<Modal {isOpen} title="Edit Profile" on:close={handleClose} maxWidth="600px">
  <form on:submit|preventDefault={handleSubmit} class="edit-profile-form">
    <!-- Banner Image -->
    <div class="banner-upload-section">
      <div
        class="banner-preview"
        style="background-image: url('{bannerImagePreview ||
          '/default-banner.jpg'}')"
        on:click={showBannerPreview}
        role="button"
        tabindex="0"
      >
        <div class="upload-button-container" on:click|stopPropagation>
          <FileUploader
            accept="image/*"
            maxSize={5 * 1024 * 1024}
            on:fileSelected={handleBannerChange}
            buttonClass="banner-upload-btn"
            buttonText={isUploadingBanner ? "Uploading..." : "Change Banner"}
            disabled={isUploading || isSubmitting}
          />
        </div>
      </div>
    </div>

    <!-- Profile Picture -->
    <div class="profile-pic-section">
      <div class="profile-pic-container">
        <!-- svelte-ignore a11y-click-events-have-key-events -->
        <img
          src={profilePicturePreview || "/default-avatar.png"}
          alt="Profile picture"
          class="profile-pic-preview"
          on:click={showProfilePicPreview}
          role="button"
          tabindex="0"
        />
        <div class="profile-pic-overlay">
          <FileUploader
            accept="image/*"
            maxSize={2 * 1024 * 1024}
            on:fileSelected={handleProfilePicChange}
            buttonClass="profile-pic-upload-btn"
            buttonText={isUploadingProfile ? "..." : "Change"}
            disabled={isUploading || isSubmitting}
            on:click={(e) => e.stopPropagation()}
          />
        </div>
      </div>
    </div>

    <!-- Form Fields -->
    <div class="form-fields">
      <!-- Name -->
      <div class="form-group">
        <label for="name">Name*</label>
        <input
          type="text"
          id="name"
          bind:value={formData.name}
          class:error={errors.name}
          placeholder="Your name"
          disabled={isSubmitting}
        />
        {#if errors.name}
          <p class="error-message">{errors.name}</p>
        {/if}
      </div>

      <!-- Username -->
      <div class="form-group">
        <label for="username">Username*</label>
        <input
          type="text"
          id="username"
          bind:value={formData.username}
          class:error={errors.username}
          placeholder="username"
          disabled={isSubmitting}
        />
        {#if errors.username}
          <p class="error-message">{errors.username}</p>
        {/if}
      </div>

      <!-- Email -->
      <div class="form-group">
        <label for="email">Email*</label>
        <input
          type="email"
          id="email"
          bind:value={formData.email}
          class:error={errors.email}
          placeholder="your@email.com"
          disabled={isSubmitting}
        />
        {#if errors.email}
          <p class="error-message">{errors.email}</p>
        {/if}
      </div>

      <!-- Bio -->
      <div class="form-group">
        <label for="bio">Bio</label>
        <textarea
          id="bio"
          bind:value={formData.bio}
          placeholder="Tell us about yourself"
          rows="3"
          disabled={isSubmitting}
        ></textarea>
      </div>

      <!-- Date of Birth -->
      <div class="form-group">
        <label for="dateOfBirth">Date of Birth</label>
        <input
          type="date"
          id="dateOfBirth"
          bind:value={formData.dateOfBirth}
          class:error={errors.dateOfBirth}
          disabled={isSubmitting}
        />
        {#if errors.dateOfBirth}
          <p class="error-message">{errors.dateOfBirth}</p>
        {/if}
      </div>

      <!-- Gender -->
      <div class="form-group">
        <label for="gender">Gender</label>
        <select
          id="gender"
          bind:value={formData.gender}
          disabled={isSubmitting}
        >
          <option value="male">Male</option>
          <option value="female">Female</option>
        </select>
      </div>

      <!-- Password -->
      <div class="form-group">
        <label for="password">New Password (leave blank to keep current)</label>
        <input
          type="password"
          id="password"
          bind:value={formData.password}
          class:error={errors.password}
          placeholder="New password"
          disabled={isSubmitting}
        />
        {#if errors.password}
          <p class="error-message">{errors.password}</p>
        {/if}
      </div>

      <!-- Confirm Password -->
      <div class="form-group">
        <label for="confirmPassword">Confirm New Password</label>
        <input
          type="password"
          id="confirmPassword"
          bind:value={formData.confirmPassword}
          class:error={errors.confirmPassword}
          placeholder="Confirm new password"
          disabled={isSubmitting}
        />
        {#if errors.confirmPassword}
          <p class="error-message">{errors.confirmPassword}</p>
        {/if}
      </div>
    </div>

    <!-- Submit Buttons -->
    <div class="form-actions">
      <button
        type="button"
        class="cancel-btn"
        on:click={handleClose}
        disabled={isUploading || isSubmitting}
      >
        Cancel
      </button>
      <button
        type="submit"
        class="save-btn"
        disabled={isUploading || isSubmitting}
      >
        {#if isUploading}
          Uploading...
        {:else if isSubmitting}
          Saving...
        {:else}
          Save Changes
        {/if}
      </button>
    </div>
  </form>
</Modal>

<!-- Image preview modal -->
<ImagePreviewModal
  imageType={currentImageType}
  allowUpload={true}
  on:imageUploaded={handleImageUploaded}
/>

<style lang="scss">
  /* Your existing styles remain the same */
  .edit-profile-form {
    width: 100%;
    position: relative;
  }

  .banner-upload-section {
    width: 100%;
    height: 150px;
    position: relative;
    margin-bottom: 50px;
  }

  .banner-preview {
    width: 100%;
    height: 100%;
    background-size: cover;
    background-position: center;
    border-radius: 12px;
    position: relative;
    overflow: hidden;

    &::before {
      content: "";
      position: absolute;
      top: 0;
      left: 0;
      width: 100%;
      height: 100%;
      background: rgba(0, 0, 0, 0.3);
      opacity: 0;
      transition: opacity 0.2s;
    }
    &:hover::before {
      opacity: 1;
    }
  }

  .upload-button-container {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    z-index: 10;
  }

  .banner-upload-btn {
    position: relative;
    opacity: 0;
    transition:
      opacity 0.2s,
      transform 0.2s;
    z-index: 5; /* Ensure button is above any other elements */
    padding: 10px 20px !important;
    background-color: rgba(29, 161, 242, 0.8) !important;
    color: white !important;
    font-weight: bold !important;
    box-shadow: 0 4px 15px rgba(0, 0, 0, 0.4) !important;

    .banner-preview:hover & {
      opacity: 1;
    }

    &:hover {
      transform: translate(-50%, -50%) scale(1.05) !important;
      background-color: rgba(29, 161, 242, 1) !important;
    }
  }

  .profile-pic-section {
    position: absolute;
    top: 120px;
    left: 20px;
  }

  .profile-pic-container {
    width: 100px;
    height: 100px;
    border-radius: 50%;
    border: 4px solid white;
    overflow: hidden;
    position: relative;
    background-color: #f0f0f0;
  }

  .profile-pic-preview {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  .profile-pic-overlay {
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    background: rgba(0, 0, 0, 0.5);
    display: flex;
    align-items: center;
    justify-content: center;
    opacity: 0;
    transition: opacity 0.2s;
    z-index: 5; /* Ensure overlay is above the image */

    &:hover {
      opacity: 1;
    }
  }

  .profile-pic-upload-btn {
    font-size: 12px;
    padding: 6px 10px;
    background-color: rgba(29, 161, 242, 0.9) !important;
    font-weight: bold !important;
    transition: transform 0.2s !important;

    &:hover {
      transform: scale(1.05) !important;
    }
  }

  .form-fields {
    display: grid;
    grid-template-columns: 1fr;
    gap: 16px;
    margin-top: 20px;
  }

  .form-group {
    display: flex;
    flex-direction: column;
    gap: 6px;

    label {
      font-size: 14px;
      font-weight: 600;
    }

    input,
    textarea,
    select {
      padding: 10px 12px;
      border: 1px solid var(--border-color, #ddd);
      border-radius: 4px;
      font-size: 15px;
      transition: border-color 0.2s;

      &:focus {
        border-color: var(--color-primary, #1da1f2);
        outline: none;
      }

      &.error {
        border-color: var(--color-danger, #e0245e);
      }

      &:disabled {
        background-color: #f7f7f7;
        cursor: not-allowed;
      }
    }

    textarea {
      resize: vertical;
      min-height: 80px;
    }

    .error-message {
      font-size: 12px;
      color: var(--color-danger, #e0245e);
      margin-top: 4px;
    }
  }

  .form-actions {
    display: flex;
    justify-content: flex-end;
    gap: 12px;
    margin-top: 24px;
    padding-top: 16px;
    border-top: 1px solid var(--border-color, #ddd);
  }

  .cancel-btn {
    padding: 10px 20px;
    border-radius: 20px;
    background: none;
    border: 1px solid var(--border-color, #ddd);
    color: var(--color-text-secondary, #536471);
    font-weight: 600;
    cursor: pointer;
    transition: background-color 0.2s;

    &:hover:not(:disabled) {
      background-color: rgba(0, 0, 0, 0.05);
    }

    &:disabled {
      opacity: 0.6;
      cursor: not-allowed;
    }
  }

  .save-btn {
    padding: 10px 20px;
    border-radius: 20px;
    background-color: var(--color-primary, #1da1f2);
    color: white;
    border: none;
    font-weight: 600;
    cursor: pointer;
    transition: background-color 0.2s;

    &:hover:not(:disabled) {
      background-color: var(--color-primary-dark, #1a91da);
    }

    &:disabled {
      opacity: 0.6;
      cursor: not-allowed;
    }
  }

  @media (max-width: 500px) {
    .profile-pic-section {
      left: 50%;
      transform: translateX(-50%);
    }

    .form-fields {
      margin-top: 40px;
    }
  }
</style>

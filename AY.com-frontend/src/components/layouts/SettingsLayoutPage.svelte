<script lang="ts">  import { onMount } from "svelte";
  import type { User, BlockedUser } from "../../lib/interface/interfaces";
  import { fontColor, fontSize, setFontColor, setFontSize, savePreferences } from "../../lib/store/fontSettingsStore";
  import { theme } from "../../lib/store/themeStore";
  import { userAPI } from "../../lib/api/user";
  import { auth } from "../../lib/api/auth";
  import { navigate } from "svelte-routing";
  import Alert from "../Alert.svelte";
  import Button from "../Button.svelte";
  import ThemeToggle from "../ThemeToggle.svelte";

  export let user: User;

  let activeTab = "display";
  let isLoading = false;
  let confirmDeactivation = false;
  let alertMessage = "";
  let alertType: "success" | "error" = "success";
  let showAlert = false;
  let blockedUsers: BlockedUser[] = [];

  let currentFontSize = $fontSize;
  let currentFontColor = $fontColor;

  const fontSizeOptions = [
    { value: "small", label: "Small" },
    { value: "medium", label: "Medium" },
    { value: "large", label: "Large" }
  ];

  const fontColorOptions = [
    { value: "default", label: "Default" },
    { value: "blue", label: "Blue" },
    { value: "yellow", label: "Yellow" },
    { value: "green", label: "Green" },
    { value: "purple", label: "Purple" }
  ];

  onMount(async () => {
    try {
      isLoading = true;
      if (activeTab === "blocked" || !blockedUsers.length) {
        const response = await userAPI.getBlockedUsers(user.user_id);
        if (response.success) {
          blockedUsers = response.data as BlockedUser[];
        }
      }
      isLoading = false;
    } catch (error) {
      console.error("Error loading blocked users:", error);
      isLoading = false;
    }
  });

  async function saveDisplaySettings() {
    try {
      isLoading = true;

      setFontSize(currentFontSize);
      setFontColor(currentFontColor);

      const success = await savePreferences(user.user_id);

      if (success) {
        showAlert = true;
        alertType = "success";
        alertMessage = "Display preferences saved successfully";
        setTimeout(() => {showAlert = false; window.location.reload();}, 3000);
      } else {
        showAlert = true;
        alertType = "error";
        alertMessage = "Failed to save preferences";
      }

      isLoading = false;
    } catch (error) {
      console.error("Error saving display settings:", error);
      showAlert = true;
      alertType = "error";
      alertMessage = "An error occurred";
      isLoading = false;
    }
  }

  async function unblockUser(userId: string) {
    try {
      isLoading = true;
      const response = await userAPI.unblockUser(user.user_id, userId);

      if (response.success) {
        blockedUsers = blockedUsers.filter(user => user.blocked_user_id !== userId);
        showAlert = true;
        alertType = "success";
        alertMessage = "User unblocked successfully";
        setTimeout(() => showAlert = false, 3000);
      } else {
        showAlert = true;
        alertType = "error";
        alertMessage = "Failed to unblock user";
      }
      isLoading = false;
    } catch (error) {
      console.error("Error unblocking user:", error);
      showAlert = true;
      alertType = "error";
      alertMessage = "An error occurred";
      isLoading = false;
    }
  }

  function deactivateAccount() {
    auth.logout();
    navigate("/login");
  }
</script>

{#if showAlert}
  <div class="alert-container">
    <Alert type={alertType} message={alertMessage} />
  </div>
{/if}

<div class="settings-page">
  <div class="settings-container">
    <div class="settings-header">
      <button type="button" class="back-button" on:click={()=>{navigate("/");}}>←</button>
      <span>Settings</span>
    </div>

    <div class="settings-content">
      <div class="settings-tabs">
        <button type="button" class="tab-button" class:active={activeTab === "display"} on:click={() => activeTab = "display"}>Display</button>
        <button type="button" class="tab-button" class:active={activeTab === "blocked"} on:click={() => activeTab = "blocked"}>Blocked Accounts</button>
        <button type="button" class="tab-button" class:active={activeTab === "account"} on:click={() => activeTab = "account"}>Your Account</button>
      </div>

      <div class="settings-panel">
        {#if activeTab === "display"}
          <div class="panel-content">
            <h2>Display Settings</h2>
            <p>Customize your viewing experience</p>

            <div class="setting-group">
              <h3>Theme</h3>
              <div class="theme-option">
                <ThemeToggle />
              </div>
            </div>

            <div class="setting-group">
              <h3>Font Size</h3>
              <div class="radio-group">
                {#each fontSizeOptions as option (option.value)}
                  <label class="radio-option">
                    <input type="radio" name="fontSize" value={option.value} bind:group={currentFontSize} />
                    <span>{option.label}</span>
                  </label>
                {/each}
              </div>
            </div>

            <div class="setting-group">
              <h3>Font Color</h3>
              <div class="radio-group color-options">
                {#each fontColorOptions as option (option.value)}
                  <label class="color-option" class:selected={currentFontColor === option.value}
                         style={option.value !== "default" ? `background-color: var(--${option.value}-color)` : ""}>
                    <input type="radio" name="fontColor" value={option.value} bind:group={currentFontColor} />
                    <span class="color-name">{option.label}</span>
                  </label>
                {/each}
              </div>
            </div>

            <div class="font-preview">
              <h4>Preview</h4>
              <div class="preview-container" style={`font-size: ${currentFontSize === "small" ? "0.875" : currentFontSize === "large" ? "1.125" : "1"}rem; 
                                                    color: ${currentFontColor !== "default" ? `var(--${currentFontColor}-color)` : "var(--text-primary)"}`}>
                <p>This is how text will appear throughout AY.com</p>
              </div>
            </div>

            <div class="button-container">
              <Button variant="primary" disabled={isLoading} on:click={saveDisplaySettings}>
                {isLoading ? "Saving..." : "Save Changes"}
              </Button>
            </div>
          </div>
        {/if}

        {#if activeTab === "blocked"}
          <div class="panel-content">
            <h2>Blocked Accounts</h2>
            <p>Manage accounts you've blocked</p>

            {#if isLoading}
              <div class="loading-state">
                <p>Loading blocked accounts...</p>
              </div>
            {:else if !blockedUsers || blockedUsers.length === 0}
              <div class="empty-state">
                <p>You haven't blocked any accounts</p>
              </div>
            {:else}
              <div class="blocked-accounts-list">
                {#each blockedUsers as blockedUser (blockedUser.blocked_user_id)}
                  <div class="blocked-user">
                    <div class="user-info">
                      <img src={blockedUser.blocked_user_details.profile_picture_url} alt={blockedUser.blocked_user_details.name} class="profile-picture" />
                      <div class="user-details">
                        <div class="user-name">{blockedUser.blocked_user_details.name}</div>
                        <div class="user-handle">@{blockedUser.blocked_user_details.username}</div>
                      </div>
                    </div>
                    <Button variant="secondary" disabled={isLoading} on:click={() => unblockUser(blockedUser.blocked_user_details.user_id)}>
                      Unblock
                    </Button>
                  </div>
                {/each}
              </div>
            {/if}
          </div>
        {/if}

        {#if activeTab === "account"}
          <div class="panel-content">
            <h2>Your Account</h2>
            <p>Manage your account settings</p>

            <div class="danger-zone">
              <h3>Danger Zone</h3>
              <p>Once you deactivate your account, you won't be able to reactivate it</p>

              {#if !confirmDeactivation}
                <Button variant="danger" on:click={() => confirmDeactivation = true}>
                  Deactivate Account
                </Button>
              {:else}
                <div class="confirm-deactivation">
                  <p class="warning-text">Are you sure you want to deactivate your account? This action cannot be undone.</p>
                  <div class="confirm-buttons">
                    <Button variant="secondary" on:click={() => confirmDeactivation = false}>
                      Cancel
                    </Button>
                    <Button variant="danger" on:click={deactivateAccount}>
                      Yes, Deactivate
                    </Button>
                  </div>
                </div>
              {/if}
            </div>
          </div>
        {/if}
      </div>
    </div>
  </div>
</div>

<style>
  .settings-page {
    min-height: 100vh;
    padding: 20px;
    background-color: var(--bg-secondary, #f7f9fa);
    color: var(--text-primary);
  }

  .settings-container {
    max-width: 1000px;
    margin: 0 auto;
    background-color: var(--bg-primary, #ffffff);
    border-radius: 16px;
    box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
    overflow: hidden;
  }

  .settings-header {
    padding: 20px;
    border-bottom: 1px solid var(--border-color, #e6ecf0);
  }

  .settings-header span {
    font-size: 24px;
    margin: 0;
    color: var(--text-primary);
  }

  .settings-content {
    display: flex;
    flex-direction: column;
  }

  .settings-tabs {
    display: flex;
    flex-wrap: wrap;
    border-bottom: 1px solid var(--border-color, #e6ecf0);
    background-color: var(--bg-primary);
  }

  .tab-button {
    padding: 15px 20px;
    border: none;
    background: none;
    font-size: 15px;
    font-weight: 500;
    color: var(--text-secondary, #536471);
    cursor: pointer;
    position: relative;
    white-space: nowrap;
  }

  .tab-button.active {
    color: var(--accent-color, #1da1f2);
  }

  .tab-button.active::after {
    content: '';
    position: absolute;
    bottom: 0;
    left: 0;
    width: 100%;
    height: 4px;
    background-color: var(--accent-color, #1da1f2);
    border-radius: 4px 4px 0 0;
  }

  .tab-button:hover:not(.active) {
    background-color: var(--hover-bg, rgba(29, 161, 242, 0.1));
  }

  .settings-panel {
    padding: 20px;
  }

  .panel-content {
    animation: fadeIn 0.3s ease-in-out;
  }

  h2 {
    font-size: 20px;
    margin: 0 0 8px 0;
  }

  h3 {
    font-size: 16px;
    margin: 12px 0 8px;
  }

  p {
    color: var(--text-secondary, #536471);
    font-size: 14px;
    margin: 0 0 24px 0;
  }

  .setting-group {
    margin-bottom: 30px;
  }

  .button-container {
    margin-top: 24px;
  }

  .radio-group {
    display: flex;
    flex-wrap: wrap;
    gap: 12px;
  }

  .radio-option {
    display: flex;
    align-items: center;
    cursor: pointer;
  }

  .radio-option span {
    margin-left: 8px;
  }

  .color-options {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(100px, 1fr));
    gap: 12px;
  }

  .color-option {
    position: relative;
    height: 40px;
    border-radius: 8px;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    border: 2px solid transparent;
    color: white;
    text-shadow: 0 1px 2px rgba(0, 0, 0, 0.5);
    background-color: var(--bg-secondary);
  }

  .color-option.selected {
    border-color: var(--accent-color, #1da1f2);
  }

  .color-option input {
    position: absolute;
    opacity: 0;
    cursor: pointer;
    height: 0;
    width: 0;
  }

  .color-name {
    font-weight: 500;
  }

  .font-preview {
    background-color: var(--bg-secondary);
    padding: 20px;
    border-radius: 8px;
    margin-bottom: 20px;
  }

  .font-preview h4 {
    margin-top: 0;
    margin-bottom: 10px;
  }

  .preview-container {
    background-color: var(--bg-primary);
    padding: 15px;
    border-radius: 8px;
  }

  .back-button {
    background: none;
    border: none;
    font-size: 20px;
    color: var(--text-primary);
    cursor: pointer;
    padding: 8px;
    border-radius: 50%;
    margin-right: 16px;
  }

  .back-button:hover {
    background-color: var(--bg-hover);
  }

  .danger-zone {
    margin-top: 30px;
    padding: 20px;
    border: 1px solid var(--danger-color, #e0245e);
    border-radius: 8px;
    background-color: var(--danger-bg, rgba(224, 36, 94, 0.1));
  }

  .danger-zone h3 {
    color: var(--danger-color, #e0245e);
    margin-top: 0;
  }

  .confirm-deactivation {
    margin-top: 16px;
  }

  .warning-text {
    color: var(--danger-color, #e0245e);
    font-weight: 600;
    margin-bottom: 16px;
  }

  .confirm-buttons {
    display: flex;
    gap: 12px;
  }

  .blocked-accounts-list {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .blocked-user {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 12px;
    border: 1px solid var(--border-color, #e6ecf0);
    border-radius: 8px;
  }

  .user-info {
    display: flex;
    align-items: center;
  }

  .profile-picture {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    object-fit: cover;
  }

  .user-details {
    margin-left: 12px;
  }

  .user-name {
    font-weight: 600;
  }

  .user-handle {
    color: var(--text-secondary, #536471);
    font-size: 14px;
  }

  .empty-state, .loading-state {
    text-align: center;
    padding: 40px 20px;
  }

  .alert-container {
    position: fixed;
    top: 20px;
    right: 20px;
    z-index: 1000;
    width: 300px;
  }

  @keyframes fadeIn {
    from {
      opacity: 0;
      transform: translateY(10px);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }

  @media (min-width: 768px) {
    .settings-content {
      flex-direction: row;
    }

    .settings-tabs {
      flex-direction: column;
      flex-wrap: nowrap;
      border-bottom: none;
      border-right: 1px solid var(--border-color, #e6ecf0);
      width: 220px;
      min-width: 220px;
      height: auto;
      padding-top: 16px;
    }

    .tab-button {
      text-align: left;
      border-radius: 0;
      padding: 15px 20px;
    }

    .tab-button.active::after {
      bottom: auto;
      left: 0;
      top: 0;
      width: 4px;
      height: 100%;
    }

    .settings-panel {
      flex: 1;
    }
  }

  @media (max-width: 767px) {
    .settings-page {
      padding: 10px;
    }

    .settings-container {
      border-radius: 8px;
    }

    .settings-header span {
      font-size: 20px;
      font-style: bold;
      font-weight: 1000;
    }

    .tab-button {
      padding: 12px;
      font-size: 14px;
    }
  }
</style>
<script lang="ts">  import { onMount } from "svelte";
  import type { User, BlockedUser } from "../../lib/interface/interfaces";
  import { fontColor, fontSize, setFontColor, setFontSize, savePreferences } from "../../lib/store/fontSettingsStore";

  import { userAPI } from "../../lib/api/user";
  import { auth } from "../../lib/api/auth";
  import { link, navigate } from "svelte-routing";
  import Alert from "../Alert.svelte";
  import Button from "../Button.svelte";
  import ThemeToggle from "../ThemeToggle.svelte";
  import Avatar from "../Avatar.svelte";
  import StateMessage from "../StateMessage.svelte";

  export let user: User;

  let activeTab = "display";
  let isLoading = false;
  let failed = false;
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
        failed = !response.success;
        if (response.success) {
          blockedUsers = response.data as BlockedUser[];
        }
      }
      isLoading = false;
    } catch (error) {
      failed = true;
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

<main>
  <div class="page-head">
    <div class="page-title">
      <h1>Settings</h1>
    </div>
    <div class="tabs">
      <button type="button" class="tab" class:active={activeTab === "display"} aria-pressed={activeTab === "display"} on:click={() => activeTab = "display"}>Display</button>
      <button type="button" class="tab" class:active={activeTab === "blocked"} aria-pressed={activeTab === "blocked"} on:click={() => activeTab = "blocked"}>Blocked accounts</button>
      <button type="button" class="tab" class:active={activeTab === "account"} aria-pressed={activeTab === "account"} on:click={() => activeTab = "account"}>Your account</button>
    </div>
  </div>

  {#if showAlert}
    <Alert type={alertType} message={alertMessage} />
  {/if}

  {#if activeTab === "display"}
    <div class="setting">
      <h2>Theme</h2>
      <div><ThemeToggle /></div>
    </div>

    <fieldset class="setting">
      <legend>Text size</legend>
      <div class="options">
        {#each fontSizeOptions as option (option.value)}
          <label>
            <input type="radio" name="fontSize" value={option.value} bind:group={currentFontSize} />
            <span>{option.label}</span>
          </label>
        {/each}
      </div>
    </fieldset>

    <fieldset class="setting">
      <legend>Text colour</legend>
      <div class="options">
        {#each fontColorOptions as option (option.value)}
          <label>
            <input type="radio" name="fontColor" value={option.value} bind:group={currentFontColor} />
            <span class={option.value}>{option.label}</span>
          </label>
        {/each}
      </div>
    </fieldset>

    <div class="setting">
      <h2>Preview</h2>
      <div class="sheet sample {currentFontSize} {currentFontColor}">
        <p>A post looks like this after you save.</p>
      </div>
    </div>

    <div class="save">
      <Button variant="primary" disabled={isLoading} on:click={saveDisplaySettings}>
        {isLoading ? "Saving..." : "Save display"}
      </Button>
    </div>
  {:else if activeTab === "blocked"}
    {#if isLoading}
      <p class="end" role="status">Loading blocked accounts...</p>
    {:else if failed}
      <StateMessage error title="Blocked accounts could not be loaded" text="The server did not answer as expected. Open this page again in a moment." />
    {:else if !blockedUsers || blockedUsers.length === 0}
      <StateMessage title="You have not blocked anybody" text="You can block an account from its profile. It is then listed here." />
    {:else}
      <ul class="sheet rows">
        {#each blockedUsers as blockedUser (blockedUser.blocked_user_id)}
          <li>
            <span class="person">
              <Avatar src={blockedUser.blocked_user_details.profile_picture_url} name={blockedUser.blocked_user_details.name} />
              <span class="person-text">
                <span class="person-name">{blockedUser.blocked_user_details.name}</span>
                <span class="person-sub">@{blockedUser.blocked_user_details.username}</span>
              </span>
            </span>
            <Button variant="secondary" size="small" disabled={isLoading} on:click={() => unblockUser(blockedUser.blocked_user_details.user_id)}>Unblock</Button>
          </li>
        {/each}
      </ul>
    {/if}
  {:else}
    <div class="setting">
      <h2>Signed in as</h2>
      <div>
        <p><strong>{user.name}</strong>, @{user.username}</p>
        <p class="hint">Name, picture and password are on your <a href="/profile" use:link>profile</a>.</p>
      </div>
    </div>
    <div class="setting">
      <h2>Log out</h2>
      <div>
        <p class="hint">This browser stays signed in until you log out. An account cannot be deactivated or deleted here yet.</p>
        {#if !confirmDeactivation}
          <Button variant="danger" on:click={() => confirmDeactivation = true}>Log out</Button>
        {:else}
          <p><strong>Log out of this browser now?</strong></p>
          <div class="actions">
            <Button variant="secondary" on:click={() => confirmDeactivation = false}>Stay signed in</Button>
            <Button variant="danger" on:click={deactivateAccount}>Yes, log out</Button>
          </div>
        {/if}
      </div>
    </div>
  {/if}
</main>

<style>
  .setting {
    display: grid;
    grid-template-columns: 160px minmax(0, 1fr);
    align-items: start;
    gap: var(--s2) var(--s5);
    padding: var(--s5) 0;
    border: 0;
    border-bottom: 1px solid var(--border-color);
  }

  .setting > div {
    display: grid;
    justify-items: start;
    gap: var(--s3);
  }

  h2,
  legend {
    padding-top: 6px;
    font-family: var(--font-head);
    font-weight: 700;
    font-size: var(--t-md);
    line-height: 1.3;
  }

  /* A legend is not a grid item, so it takes its place in the left column by floating */
  legend {
    float: left;
    width: 160px;
  }

  .setting > .options {
    display: flex;
    flex-wrap: wrap;
    grid-column: 2;
    gap: 0 var(--s5);
  }

  .options label {
    display: flex;
    align-items: center;
    gap: var(--s2);
    min-height: 44px;
    font-weight: 600;
  }

  .setting > .sample {
    width: 100%;
    padding: var(--s4) 20px;
  }

  .save {
    padding: var(--s5) 0 var(--s5) 184px;
  }

  .rows {
    padding: var(--s1) 20px;
  }

  @media (max-width: 700px) {
    .setting {
      grid-template-columns: minmax(0, 1fr);
      padding: var(--s4) 0;
    }

    legend {
      float: none;
    }

    .setting > .options {
      grid-column: 1;
    }

    .save {
      padding-left: 0;
    }
  }

  .small { font-size: 0.875em; }
  .large { font-size: 1.125em; }
  .blue { color: var(--blue-color); }
  .yellow { color: var(--yellow-color); }
  .green { color: var(--green-color); }
  .purple { color: var(--purple-color); }
</style>

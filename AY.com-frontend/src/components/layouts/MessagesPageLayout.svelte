<script lang="ts">
  import { onMount, onDestroy } from "svelte";
  import type { Conversation, Message, User } from "../../lib/interface/interfaces";
  import { messageAPI } from "../../lib/api/message";
  import { userAPI } from "../../lib/api/user";
  import { formatTimestamp, formatChatTimestamp } from "../../utils/helper";
  import ConversationContainer from "../ConversationContainer.svelte";
  import { websocketService, messageStore, activeConversation, connected, webSocketErrMessage } from "../../lib/api/websocket";
  import type { ResponseFormat } from "../../utils/payload";
  import InviteParticipantModal from "../InviteParticipantModal.svelte";
  import CreateConversationModal from "../CreateConversationModal.svelte";
  import Avatar from "../Avatar.svelte";
  import Icon from "../Icon.svelte";
  import VerifiedBadge from "../VerifiedBadge.svelte";
  import { dialog } from "../../lib/actions/dialog";
  import Alert from "../Alert.svelte";

  export let user: User;

  let selectedConversation: Conversation | null = null;
  let selectedConversationId: string | null = null;
  let messages: Message[] = [];
  let filteredMessages: Message[] = [];
  let isLoadingMessages = false;
  let loadFailed = false;
  let messageText = "";
  const showNewMessageModal = false;
  let searchUserInput = "";
  let searchResults: User[] = [];
  let selectedUsers: User[] = [];
  let isSearching = false;
  let isCreatingConversation = false;
  let isWebSocketConnected = false;
  let messagesContainer: HTMLElement;
  let showMediaPreview = false;
  let mediaFiles: File[] = [];
  let mediaPreviewUrls: string[] = [];
  let mediaTypes: string[] = [];
  let fileInput: HTMLInputElement;
  let currentMediaIndex = 0;
  let showConversationInfoModal = false;
  let showDeleteConfirmModal = false;
  let searchMessagesText = "";
  let showInviteParticipantModal = false;
  let showCreateConversationModal = false;
  let errMessage = "";
  let errorCount = 0;
  let unsendRefreshInterval: number;

  const unsubscribeConnected = connected.subscribe(value => {
    isWebSocketConnected = value;
  });

  const unsubscribeMessages = messageStore.subscribe(value => {
    if (value.length > 0) {
      messages = value;
      filterMessages();
    }
  });

  const unsubscribeConversation = activeConversation.subscribe(value => {
    if (value){
      selectedConversationId = value;
    }
  });

  const unsubscribeWebSocketErrMessage = webSocketErrMessage.subscribe(value => {
    if (value){
      showError(value);
      // A store ignores a repeated value, so the same error twice would show only once.
      webSocketErrMessage.set(null);
    }
  });

  function showError(message: string) {
    errMessage = message;
    errorCount += 1;
  }

  onMount(() => {
    if (user && user.user_id) {
      websocketService.connect(user.user_id);
    }

    unsendRefreshInterval = window.setInterval(() => {
      messages = [...messages];
    }, 5000);
  });

  onDestroy(() => {
    if (selectedConversation?.conversation_id) {
      websocketService.leaveConversation(selectedConversation.conversation_id);
    }
    websocketService.disconnect();
    activeConversation.set(null);

    unsubscribeConnected();
    unsubscribeMessages();
    unsubscribeConversation();
    unsubscribeWebSocketErrMessage();

    mediaPreviewUrls.forEach(url => URL.revokeObjectURL(url));

    if (unsendRefreshInterval) {
      clearInterval(unsendRefreshInterval);
    }
  });

  async function fetchMessages(conversationId: string | null) {
    if (!conversationId) return;

    isLoadingMessages = true;
    loadFailed = false;
    activeConversation.set(conversationId);

    try {
      if (isWebSocketConnected) {
        websocketService.joinConversation(conversationId);
      }

      const response = await messageAPI.getMessages(conversationId);
      if (response.success && response.data) {
        messageStore.set(response.data.messages || []);
      } else {
        loadFailed = !response.success;
      }
    } catch (error) {
      loadFailed = true;
      console.error("Failed to fetch messages:", error);
    } finally {
      isLoadingMessages = false;
    }
  }

  function selectConversation(conversation: Conversation) {
    activeConversation.set(conversation.conversation_id);
    selectedConversation = conversation;
    fetchMessages(conversation.conversation_id);
    resetMediaState();
  }

  function resetMediaState() {
    mediaPreviewUrls.forEach(url => URL.revokeObjectURL(url));
    mediaFiles = [];
    mediaPreviewUrls = [];
    mediaTypes = [];
    showMediaPreview = false;
    currentMediaIndex = 0;
  }

  async function sendMessage() {
    if (!selectedConversation?.conversation_id || (!messageText?.trim() && mediaFiles.length === 0)) return;

    try {
      const messageContent = messageText.trim();
      messageText = "";

      const filesToSend = [...mediaFiles];

      if (filesToSend.length > 0) {
        const formData = new FormData();

        formData.append("conversationId", selectedConversation.conversation_id);
        if (messageContent) {
          formData.append("content", messageContent);
        }

        filesToSend.forEach((file, index) => {
          const type = mediaTypes[index] || file.type;

          if (type.startsWith("video/")) {
            formData.append("videos", file);
          } else if (type === "image/gif") {
            formData.append("gifs", file);
          } else if (type.startsWith("image/")) {
            formData.append("images", file);
          } else {
            formData.append("files", file);
          }
        });

        resetMediaState();

        const response = await messageAPI.sendMessageWithMedia(
          selectedConversation.conversation_id,
          formData
        );

        if (response.success) {
          fetchMessages(selectedConversation.conversation_id);
        }
      } else if (messageContent) {
        if (isWebSocketConnected) {
          websocketService.sendMessage(selectedConversation.conversation_id, messageContent);
        } else {
          const response = await messageAPI.sendMessage(
            selectedConversation.conversation_id,
            messageContent
          );

          if (response.success) {
            fetchMessages(selectedConversation.conversation_id);
          }
        }
      }
    } catch (error) {
      console.error("Failed to send message:", error);
      showError(error instanceof Error ? error.message : "Your message was not sent. Please try again later.");
    }
  }

  function unsendMessage(messageId: string) {
    if (isWebSocketConnected) {
      websocketService.unsendMessage(messageId);
    } else {
      messageAPI.unsendMessage(messageId).then(() => {
        if (selectedConversation?.conversation_id) {
          fetchMessages(selectedConversation.conversation_id);
        }
      });
    }
  }

  function openNewMessageModal() {
    showCreateConversationModal = true;
  }

  function closeNewMessageModal() {
    showCreateConversationModal = false;
  }

  async function handleAddParticipants(event: CustomEvent) {
    if (!selectedConversation) return;

    const { userIds } = event.detail;

    try {
      for (const userId of userIds) {

        const response = await messageAPI.addParticipant(
          selectedConversation.conversation_id,
          userId
        );

        if (!response.success) {
          console.error("Failed to add participant:", response.message);
        }
      }

      if (selectedConversation?.conversation_id) {
        const updatedConversation = await messageAPI.getConversationById(
          selectedConversation.conversation_id
        );

        if (updatedConversation.success && updatedConversation.data) {
          selectedConversation = updatedConversation.data;

          showInviteParticipantModal = false;
        }
      }
    } catch (error) {
      console.error("Failed to add participants:", error);
    }
  }

  async function handleCreateConversation(event: CustomEvent) {
    const { userIds, isGroup } = event.detail;

    try {
      const response = await messageAPI.createConversation(userIds, isGroup);

      if (response.success && response.data && response.data.conversation_id) {
        showInviteParticipantModal = false;

        const newConversationResponse = await messageAPI.getConversationById(response.data.conversation_id);
        if (newConversationResponse.success && newConversationResponse.data) {
          selectConversation(newConversationResponse.data);
        }
      }
    } catch (error) {
      console.error("Failed to create conversation:", error);
    }
  }

  async function searchUsers() {
    if (!searchUserInput?.trim()) {
      searchResults = [];
      return;
    }

    isSearching = true;
    try {
      const response = await userAPI.getAllUsers();
      if (response.success && response.data) {
        const allUsers = response.data.users || [];
        searchResults = allUsers.filter((u : User) =>
          u && u.user_id && u.user_id !== user.user_id &&
          (
            (u.username?.toLowerCase().includes(searchUserInput.toLowerCase())) ||
            (u.name?.toLowerCase().includes(searchUserInput.toLowerCase()))
          ) &&
          !selectedUsers.some(selected => selected.user_id === u.user_id)
        );
      }
    } catch (error) {
      console.error("Failed to search users:", error);
      searchResults = [];
    } finally {
      isSearching = false;
    }
  }

  function selectUser(selectedUser: User) {
    if (!selectedUser?.user_id) return;
    selectedUsers = [...selectedUsers, selectedUser];
    searchResults = searchResults.filter(u => u.user_id !== selectedUser.user_id);
    searchUserInput = "";
  }

  function removeSelectedUser(userId: string) {
    if (!userId) return;
    selectedUsers = selectedUsers.filter(u => u.user_id !== userId);
  }

  async function createConversation() {
    if (selectedUsers.length === 0) return;

    isCreatingConversation = true;
    try {
      const userIds = selectedUsers.map(u => u.user_id).filter(Boolean);
      if (userIds.length === 0) {
        isCreatingConversation = false;
        return;
      }

      const response = await messageAPI.createConversation(userIds);

      if (response.success) {
        closeNewMessageModal();

        if (response.data && response.data.conversation_id) {
          const newConversationResponse = await messageAPI.getConversationById(response.data.conversation_id);
          if (newConversationResponse.success && newConversationResponse.data) {
            selectConversation(newConversationResponse.data);
          }
        }
      }
    } catch (error) {
      console.error("Failed to create conversation:", error);
    } finally {
      isCreatingConversation = false;
    }
  }

  function getOtherParticipants(conversation: Conversation): User[] {
    if (!conversation?.participants) {
      return [];
    }

    return conversation.participants
      .filter(p => p?.user_id !== user?.user_id);
  }

  function getConversationTitle(conversation: Conversation): string {
    if (!conversation) return "Conversation";

    if (conversation?.is_group) {
      const otherParticipants = getOtherParticipants(conversation);
      return otherParticipants.map(u => u?.name || "User").join(", ");
    } else {
      const otherParticipants = getOtherParticipants(conversation);
      if (otherParticipants.length === 0) return "Conversation";
      return otherParticipants.map(u => u?.name || "User").join(", ");
    }
  }

  function handleFileChange(event: Event) {
    const input = event.target as HTMLInputElement;
    if (!input.files || input.files.length === 0) return;

    const newFiles = Array.from(input.files);

    mediaFiles = [...mediaFiles, ...newFiles];

    newFiles.forEach(file => {
      mediaPreviewUrls = [...mediaPreviewUrls, URL.createObjectURL(file)];
      mediaTypes = [...mediaTypes, file.type];
    });

    showMediaPreview = true;
    input.value = "";
  }

  function removeMediaFile(index: number) {
    if (index >= 0 && index < mediaFiles.length) {
      URL.revokeObjectURL(mediaPreviewUrls[index]);

      mediaFiles = mediaFiles.filter((_, i) => i !== index);
      mediaPreviewUrls = mediaPreviewUrls.filter((_, i) => i !== index);
      mediaTypes = mediaTypes.filter((_, i) => i !== index);

      if (mediaFiles.length === 0) {
        showMediaPreview = false;
      }

      if (currentMediaIndex >= mediaPreviewUrls.length) {
        currentMediaIndex = Math.max(0, mediaPreviewUrls.length - 1);
      }
    }
  }

  function nextMedia() {
    if (mediaPreviewUrls.length > 1) {
      currentMediaIndex = (currentMediaIndex + 1) % mediaPreviewUrls.length;
    }
  }

  function prevMedia() {
    if (mediaPreviewUrls.length > 1) {
      currentMediaIndex = (currentMediaIndex - 1 + mediaPreviewUrls.length) % mediaPreviewUrls.length;
    }
  }

  function isVideoFile(type: string): boolean {
    return type.startsWith("video/");
  }


  function openMediaSelector() {
    if (fileInput) {
      fileInput.click();
    }
  }

  function toggleConversationInfoModal() {
    showConversationInfoModal = !showConversationInfoModal;
  }

  async function deleteConversation() {
    if (!selectedConversation?.conversation_id) return;

    try {
      const response = await messageAPI.deleteConversation(selectedConversation.conversation_id);
      if (response.success) {
        selectedConversation = null;
        showDeleteConfirmModal = false;
        window.location.reload();
      }
    } catch (error) {
      console.error("Failed to delete conversation:", error);
    }
  }

  async function removeParticipant(userId: string) {
    if (!selectedConversation?.conversation_id || !userId) return;

    try {
      const response : ResponseFormat = await messageAPI.removeParticipant(selectedConversation.conversation_id, userId);
      if (response.success) {
        selectedConversation = null;
        showDeleteConfirmModal = false;
        window.location.reload();
      }
    } catch (error) {
      console.error("Failed to remove participant:", error);
    }
  }

  function filterMessages() {
    filteredMessages = messages.filter(message => {
      return (
        !searchMessagesText ||
        message.content?.toLowerCase().includes(searchMessagesText.toLowerCase())
      );
    });
  }

  function canUnsendMessage(message: Message): boolean {
    if (message.is_unsent) {
      return false;
    }

    try {
      const timestamp = message.created_at?.seconds
        ? new Date(message.created_at.seconds * 1000)
        : new Date();

      const currentDate = new Date();
      const diffMs = currentDate.getTime() - timestamp.getTime();
      const diffMinutes = diffMs / 60000;

      return diffMinutes < 1;
    } catch (error) {
      console.error("Date parsing error, allowing unsend by default:", error);
      return true;
    }
  }

  $: if (searchMessagesText !== undefined) {
    filterMessages();
  }

  $: if (searchUserInput && searchUserInput.length > 2) {
    searchUsers();
  }
</script>

<main class="messages-page" class:open={selectedConversation}>
  <h1 class="sr-only">Messages</h1>
  <div class="conversations-column">
    <div class="page-title">
      <h2>Messages</h2>
      <div class="header-icons">
        <button type="button" class="btn small compose-button" on:click={openNewMessageModal}><Icon name="plus" size={18} /> New message</button>
      </div>
    </div>
    <ConversationContainer {user} {selectedConversation} onSelectConversation={selectConversation} on:newConversation={openNewMessageModal} />
  </div>

  <div class="chat">
    {#if selectedConversation}
      <div class="chat-head">
        <button type="button" class="icon-btn back" aria-label="Back to conversations" on:click={() => selectedConversation = null}><Icon name="back" /></button>
        <div class="who">
          <h2>{getConversationTitle(selectedConversation)}</h2>
          <p>
            {#if selectedConversation.is_group}
              {selectedConversation.participants?.length || 0} people
            {:else}
              @{getOtherParticipants(selectedConversation)[0]?.username || "user"}
            {/if}
          </p>
        </div>
        <span class="status {isWebSocketConnected ? "good" : "wait"}" title={isWebSocketConnected ? "New messages arrive by themselves" : "New messages arrive when you open the conversation again"}>{isWebSocketConnected ? "Live" : "Offline"}</span>
        {#if selectedConversation.is_group}
          <button type="button" class="icon-btn" on:click={() => showInviteParticipantModal = true} aria-label="Add people" title="Add people"><Icon name="invite" /></button>
        {/if}
        <button type="button" class="icon-btn" on:click={toggleConversationInfoModal} aria-label="Conversation details" title="Conversation details"><Icon name="info" /></button>
      </div>

      <label class="search">
        <Icon name="search" size={18} />
        <span class="sr-only">Search in this conversation</span>
        <input type="text" class="input" placeholder="Search in this conversation" bind:value={searchMessagesText} />
      </label>

      <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
      <div class="messages-container" bind:this={messagesContainer} role="region" aria-label="Messages" tabindex="0">
        {#if isLoadingMessages}
          <p class="note" role="status">Loading messages...</p>
        {:else if loadFailed}
          <p class="note" role="alert">The messages could not be loaded. Open the conversation again.</p>
        {:else if messages.length === 0}
          <p class="note">No messages yet. Write the first one below.</p>
        {:else if filteredMessages.length === 0}
          <p class="note">No message contains "{searchMessagesText}".</p>
        {:else}
          <ol>
            {#each filteredMessages as message, i (message.message_id)}
              {@const mine = message.sender_id === user.user_id}
              {@const follows = filteredMessages[i - 1]?.sender_id === message.sender_id}
              <li class="message-item {mine ? "outgoing" : "incoming"}" class:follows>
                {#if !mine}
                  <span class="picture">{#if !follows}<Avatar src={message.sender?.profile_picture_url} name={message.sender?.name || "U"} size={34} />{/if}</span>
                {/if}
                <div class="bubble" class:unsent={message.is_unsent}>
                  {#if !mine && !follows && selectedConversation.is_group}
                    <p class="sender">{message.sender?.name || "Unknown"}</p>
                  {/if}
                  {#if message.is_unsent}
                    <em>This message was unsent</em>
                  {:else}
                    {#if message.content}
                      <p>{message.content}</p>
                    {/if}
                    {#each message.media || [] as media (media.media_id)}
                      {#if media.media_type.startsWith("video")}
                        <!-- svelte-ignore a11y_media_has_caption -->
                        <video controls>
                          <source src={media.media_url} type={media.media_type}>
                        </video>
                      {:else if media.media_type.startsWith("image") || media.media_type === "gif"}
                        <img src={media.media_url} alt="Attachment from {mine ? "you" : message.sender?.name || "this person"}" />
                      {/if}
                    {/each}
                    <span class="sent">{message.created_at ? formatChatTimestamp(message.created_at) : ""}</span>
                  {/if}
                </div>
                {#if mine && !message.is_unsent && canUnsendMessage(message)}
                  <button type="button" class="icon-btn" aria-label="Unsend message" title="Unsend (possible for one minute)" on:click={() => {
                    if (selectedConversation?.conversation_id) {
                      unsendMessage(message.message_id);
                    }
                  }}><Icon name="undo" size={18} /></button>
                {/if}
              </li>
            {/each}
          </ol>
        {/if}
      </div>

      <div class="write">
        {#if errMessage !== ""}
          {#key errorCount}
            <Alert message={errMessage} type="error" on:close={() => errMessage = ""} />
          {/key}
        {/if}

        {#if showMediaPreview}
          <div class="preview">
            {#if isVideoFile(mediaTypes[currentMediaIndex])}
              <!-- svelte-ignore a11y_media_has_caption -->
              <video controls src={mediaPreviewUrls[currentMediaIndex]}></video>
            {:else}
              <img src={mediaPreviewUrls[currentMediaIndex]} alt="Selected attachment {currentMediaIndex + 1}" />
            {/if}
            <div class="actions">
              {#if mediaPreviewUrls.length > 1}
                <button type="button" class="icon-btn" aria-label="Previous attachment" on:click={prevMedia}><Icon name="left" /></button>
                <span class="hint">{currentMediaIndex + 1} of {mediaPreviewUrls.length}</span>
                <button type="button" class="icon-btn" aria-label="Next attachment" on:click={nextMedia}><Icon name="right" /></button>
              {/if}
              <button type="button" class="btn small" on:click={() => removeMediaFile(currentMediaIndex)}>Remove</button>
            </div>
          </div>
        {/if}

        <div class="line">
          <button type="button" class="icon-btn" aria-label="Add pictures or a video" title="Add pictures or a video" on:click={openMediaSelector}><Icon name="image" /></button>
          <input type="file" multiple hidden bind:this={fileInput} accept="image/*,video/*,.gif" aria-label="Pictures or videos" on:change={handleFileChange} />
          <textarea
            class="input"
            rows="1"
            placeholder="Start a new message"
            aria-label="Your message"
            bind:value={messageText}
            on:keydown={(e) => e.key === "Enter" && !e.shiftKey && (e.preventDefault(), sendMessage())}
          ></textarea>
          <button type="button" class="send" aria-label="Send" on:click={sendMessage} disabled={!messageText.trim() && mediaFiles.length === 0}><Icon name="send" /></button>
        </div>
      </div>
    {:else}
      <div class="nothing">
        <Icon name="message" size={40} />
        <h2>No conversation is open</h2>
        <p>Choose one from the list, or write to somebody new.</p>
        <button type="button" class="btn primary" on:click={openNewMessageModal}>Write a message</button>
      </div>
    {/if}
  </div>
</main>

<InviteParticipantModal
  visible={showInviteParticipantModal}
  currentParticipantIds={selectedConversation?.participants?.map(p => p.user_id) || []}
  isExistingConversation={!!selectedConversation}
  conversationId={selectedConversation?.conversation_id || null}
  currentUser={user}
  on:close={() => showInviteParticipantModal = false}
  on:createConversation={handleCreateConversation}
  on:addParticipants={handleAddParticipants}
/>

<CreateConversationModal
  isOpen={showCreateConversationModal}
  currentUser={user}
  onClose={() => showCreateConversationModal = false}
  onConversationCreated={(conversationId) => {
    messageAPI.getConversationById(conversationId).then(response => {
      if (response.success && response.data) {
        selectConversation(response.data);
      }
    });
  }}
/>

{#if showConversationInfoModal && selectedConversation}
<div class="overlay">
  <div class="dialog" aria-label="Conversation details" use:dialog={toggleConversationInfoModal}>
    <div class="dialog-head">
      <h2>{selectedConversation.is_group ? "Group" : "Conversation"}</h2>
      <button type="button" class="icon-btn" aria-label="Close details" on:click={toggleConversationInfoModal}><Icon name="close" /></button>
    </div>
    <div class="dialog-body">
      <p class="hint">Started {selectedConversation.created_at ? formatTimestamp(selectedConversation.created_at) : "at an unknown time"}, {selectedConversation.participants?.length || 0} people</p>
      <ul class="rows">
        {#each selectedConversation.participants || [] as participant (participant.user_id)}
          <li>
            <span class="person">
              <Avatar src={participant.profile_picture_url} name={participant.name || "U"} />
              <span class="person-text">
                <span class="person-name">{participant.name}{#if participant.is_verified}<VerifiedBadge size="small" />{/if}</span>
                <span class="person-sub">@{participant.username}</span>
              </span>
            </span>
            {#if selectedConversation.is_group && participant.user_id !== user.user_id}
              <button type="button" class="btn small" aria-label="Remove {participant.name}" on:click={() => removeParticipant(participant.user_id)}>Remove</button>
            {/if}
          </li>
        {/each}
      </ul>
    </div>
    <div class="dialog-foot">
      <button type="button" class="btn danger" on:click={() => showDeleteConfirmModal = true}>Delete conversation</button>
      {#if selectedConversation.is_group}
        <button type="button" class="btn" on:click={() => showInviteParticipantModal = true}>Add people</button>
      {/if}
    </div>
  </div>
</div>
{/if}

{#if showDeleteConfirmModal}
<div class="overlay">
  <div class="dialog" aria-label="Delete this conversation?" use:dialog={() => showDeleteConfirmModal = false}>
    <div class="dialog-head">
      <h2>Delete this conversation?</h2>
      <button type="button" class="icon-btn" aria-label="Close delete question" on:click={() => showDeleteConfirmModal = false}><Icon name="close" /></button>
    </div>
    <div class="dialog-body">
      <p>Its messages cannot be restored.</p>
    </div>
    <div class="dialog-foot">
      <button type="button" class="btn" on:click={() => showDeleteConfirmModal = false}>Keep it</button>
      <button type="button" class="btn danger" on:click={deleteConversation}>Delete</button>
    </div>
  </div>
</div>
{/if}

<style>
  .messages-page {
    display: grid;
    grid-template-rows: 100%;
    grid-template-columns: 330px minmax(0, 1fr);
    gap: var(--s5);
    height: 100%;
    padding: var(--s5) 0;
  }

  .conversations-column {
    display: flex;
    flex-direction: column;
    gap: var(--s4);
    min-width: 0;
    min-height: 0;
  }

  .chat {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    border: 1px solid var(--border-color);
    border-radius: var(--r3);
    background: var(--bg-primary);
    overflow: hidden;
  }

  .chat-head {
    display: flex;
    align-items: center;
    gap: var(--s1);
    padding: var(--s3) var(--s3) var(--s2) 20px;
  }

  .back {
    display: none;
  }

  .who {
    flex: 1;
    min-width: 0;
  }

  .who h2,
  .who p {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .who h2 {
    font-size: var(--t-lg);
  }

  .who p {
    color: var(--text-secondary);
    font-size: var(--t-sm);
  }

  .chat-head .status {
    margin-right: var(--s2);
  }

  .chat > .search {
    flex: none;
    margin: 0 20px;
    padding-bottom: var(--s3);
    border-bottom: 1px solid var(--border-color);
  }

  .chat > .search > :global(svg) {
    top: calc(50% - 6px);
  }

  /* Reversed, so a conversation opens at its newest message */
  .messages-container {
    display: flex;
    flex: 1;
    flex-direction: column-reverse;
    min-height: 0;
    padding: var(--s4) 20px;
    overflow-y: auto;
  }

  .messages-container:focus-visible {
    outline-offset: -3px;
  }

  .note {
    margin: auto;
    color: var(--text-secondary);
    text-align: center;
  }

  ol {
    display: grid;
    gap: var(--s4);
    margin-bottom: auto;
  }

  .message-item {
    display: flex;
    align-items: flex-end;
    gap: var(--s2);
  }

  .message-item.follows {
    margin-top: -10px;
  }

  .outgoing {
    flex-direction: row-reverse;
  }

  .picture {
    flex: none;
    align-self: flex-start;
    width: 34px;
  }

  .bubble {
    max-width: min(80%, 46ch);
    padding: 9px 14px;
    border-radius: var(--r2);
    background: var(--bg-tertiary);
    line-height: 1.45;
    overflow-wrap: anywhere;
  }

  .outgoing .bubble {
    background: var(--accent-color);
    color: var(--on-accent);
  }

  .bubble.unsent {
    border: 1px dashed var(--border-strong);
    background: none;
    color: var(--text-secondary);
  }

  .bubble p {
    white-space: pre-wrap;
  }

  .sender {
    font-weight: 700;
    font-size: var(--t-sm);
  }

  .bubble img,
  .bubble video {
    width: 320px;
    aspect-ratio: 4 / 3;
    margin: 6px 0;
    border-radius: var(--r1);
    object-fit: cover;
  }

  .sent {
    display: block;
    color: var(--text-secondary);
    font-size: var(--t-xs);
  }

  .outgoing .sent {
    color: inherit;
    text-align: right;
  }

  .write {
    padding: var(--s3) var(--s3) var(--s3) 14px;
    border-top: 1px solid var(--border-color);
  }

  .line {
    display: flex;
    align-items: flex-end;
    gap: var(--s2);
  }

  .line .icon-btn {
    margin-bottom: 2px;
  }

  .line textarea {
    flex: 1;
    min-width: 0;
    max-height: 160px;
    resize: none;
    field-sizing: content;
  }

  .send {
    display: grid;
    flex: none;
    place-items: center;
    width: 62px;
    height: 44px;
    background: var(--accent-color);
    color: var(--on-accent);
    clip-path: polygon(23px 0, 100% 0, calc(100% - 23px) 100%, 0 100%);
  }

  .send:hover:not(:disabled) {
    background: var(--accent-hover);
  }

  .send:active:not(:disabled) {
    background: var(--text-primary);
    color: var(--bg-primary);
  }

  .send:disabled {
    background: var(--border-color);
    color: var(--text-secondary);
  }

  /* The shape clips an outer ring, so the focus is drawn inside it */
  .send:focus-visible {
    outline: none;
    background: var(--text-primary);
    color: var(--bg-primary);
  }

  .preview {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--s3);
    padding-bottom: var(--s3);
  }

  .preview img,
  .preview video {
    width: 200px;
    aspect-ratio: 4 / 3;
    border-radius: var(--r2);
    object-fit: cover;
  }

  .nothing {
    display: grid;
    justify-items: start;
    gap: var(--s2);
    margin: auto;
    padding: var(--s5);
    color: var(--text-secondary);
  }

  .nothing h2 {
    color: var(--text-primary);
    font-size: var(--t-lg);
  }

  .nothing .btn {
    margin-top: var(--s3);
  }

  @media (max-width: 1100px) {
    .messages-page {
      grid-template-columns: 280px minmax(0, 1fr);
      gap: var(--s4);
    }
  }

  @media (max-width: 760px) {
    .messages-page {
      grid-template-columns: minmax(0, 1fr);
      padding: var(--s3) 0;
    }

    .messages-page .chat,
    .messages-page.open .conversations-column {
      display: none;
    }

    .messages-page.open {
      margin: 0 calc(-1 * var(--s3));
      padding: 0;
    }

    .messages-page.open .chat {
      display: flex;
      border: 0;
      border-radius: 0;
    }

    .back {
      display: grid;
    }

    .chat-head {
      padding: var(--s2);
    }

    .chat > .search {
      margin: 0 var(--s3);
    }

    .messages-container {
      padding: var(--s3);
    }

    .who h2 {
      font-size: var(--t-md);
    }

    .bubble {
      max-width: 84%;
    }
  }
</style>

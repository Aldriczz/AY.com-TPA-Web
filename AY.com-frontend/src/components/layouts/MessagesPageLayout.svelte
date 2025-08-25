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
    import Alert from "../Alert.svelte";

  export let user: User;

  let selectedConversation: Conversation | null = null;
  let selectedConversationId: string | null = null;
  let messages: Message[] = [];
  let filteredMessages: Message[] = [];
  let isLoadingMessages = false;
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
      errMessage = value;
    }
  });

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
    activeConversation.set(conversationId);

    try {
      if (isWebSocketConnected) {
        websocketService.joinConversation(conversationId);
      }

      const response = await messageAPI.getMessages(conversationId);
      if (response.success && response.data) {
        messageStore.set(response.data.messages || []);
      }
    } catch (error) {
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
        console.log(`Adding user ${userId} to conversation ${selectedConversation.conversation_id}`);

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

  function isGifFile(type: string): boolean {
    return type === "image/gif";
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
        if (selectedConversation) {
          selectedConversation.Participants = selectedConversation.Participants.filter(p => p.user_id !== userId);
        }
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
      let timestamp;

      if (message.created_at && typeof message.created_at === "object") {
        if (message.created_at.seconds) {
          timestamp = new Date(message.created_at.seconds * 1000);
        } else {
          timestamp = new Date();
        }
      }

      const currentDate = new Date();
      const diffMs = currentDate.getTime() - timestamp.getTime();
      const diffMinutes = diffMs / 60000;

      return diffMinutes < 1;
    } catch (error) {
      console.log("Date parsing error, allowing unsend by default:", error);
      return true;
    }
  }

  $: if (searchMessagesText) {
    filterMessages();
  }

  $: if (searchUserInput && searchUserInput.length > 2) {
    searchUsers();
  }
</script>

<div class="main-content">
  <div class="conversations-column">
    <div class="header">
      <h1>Messages</h1>
      <div class="header-icons">
        <button type="button" class="icon-button compose-button" on:click={openNewMessageModal}>
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <g><path d="M1.998 5.5c0-1.381 1.119-2.5 2.5-2.5h15c1.381 0 2.5 1.119 2.5 2.5v13c0 1.381-1.119 2.5-2.5 2.5h-15c-1.381 0-2.5-1.119-2.5-2.5v-13zm2.5-.5c-.276 0-.5.224-.5.5v2.764l8 3.638 8-3.636V5.5c0-.276-.224-.5-.5-.5h-15zm15.5 5.463l-8 3.636-8-3.638V18.5c0 .276.224.5.5.5h15c.276 0 .5-.224.5-.5v-8.037z" fill="currentColor"></path></g>
          </svg>
        </button>
      </div>
    </div>

    <div class="conversations-view">
      <ConversationContainer
        {user}
        {selectedConversation}
        onSelectConversation={selectConversation}
        on:newConversation={openNewMessageModal}
      />
    </div>
  </div>

  <div class="messages-column">
    {#if selectedConversation}
      <div class="thread-header">
        {#if selectedConversation}
          <div class="thread-info">
            <div class="thread-name">{getConversationTitle(selectedConversation)}</div>
            {#each getOtherParticipants(selectedConversation) as otherParticipant, i (i)}
              {#if i === 0}
                <div class="thread-handle">@{otherParticipant?.username || "user"}</div>
              {/if}
            {/each}
          </div>
          <div class="header-actions">
            {#if isWebSocketConnected}
              <div class="connection-status connected">Live</div>
            {:else}
              <div class="connection-status disconnected">Offline</div>
            {/if}

            {#if selectedConversation.is_group}
              <button type="button" class="icon-button compose-button" on:click={() => showInviteParticipantModal = true} title="Add participants">
                <svg viewBox="0 0 24 24" width="22" height="22">
                  <g><path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm5 11h-4v4h-2v-4H7v-2h4V7h2v4h4v2z" fill="currentColor"></path></g>
                </svg>
              </button>
            {/if}

            <button type="button" class="icon-button compose-button" on:click={toggleConversationInfoModal} title="Conversation info">
              <svg viewBox="0 0 24 24" width="22" height="22">
                <g><path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm1 15h-2v-6h2v6zm0-8h-2V7h2v2z" fill="currentColor"></path></g>
            </button>
          </div>
        {/if}
      </div>

      <div class="message-search-container">
        <svg viewBox="0 0 24 24" aria-hidden="true" class="search-icon">
          <g><path d="M10.25 3.75c-3.59 0-6.5 2.91-6.5 6.5s2.91 6.5 6.5 6.5c1.795 0 3.419-.726 4.596-1.904 1.178-1.177 1.904-2.801 1.904-4.596 0-3.59-2.91-6.5-6.5-6.5zm-8.5 6.5c0-4.694 3.806-8.5 8.5-8.5s8.5 3.806 8.5 8.5c0 1.986-.682 3.815-1.824 5.262l4.781 4.781-1.414 1.414-4.781-4.781c-1.447 1.142-3.276 1.824-5.262 1.824-4.694 0-8.5-3.806-8.5-8.5z" fill="currentColor"></path></g>
        </svg>
        <input
          type="text"
          placeholder="Search in conversation"
          bind:value={searchMessagesText}
          aria-label="Search messages"
        />
      </div>

      <div class="messages-container" bind:this={messagesContainer}>
        {#if isLoadingMessages}
          <div class="loading-spinner">Loading messages...</div>
        {:else if messages.length === 0}
          <div class="no-messages">
            <p>No messages yet. Start the conversation!</p>
          </div>
        {:else}
          <div class="messages-list-container">
            {#each filteredMessages as message (message.message_id)}
              <div class="message-item {message.sender_id === user.user_id ? "outgoing" : "incoming"}">
                {#if message.sender_id !== user.user_id}
                  <div class="message-avatar">
                    {#if message.sender?.profile_picture_url}
                      <img src={message.sender.profile_picture_url} alt="Sender Avatar" class="avatar-small" />
                    {:else}
                      <div class="avatar-text-small">{message.sender?.name?.slice(0, 1).toUpperCase() || "U"}</div>
                    {/if}
                  </div>
                {/if}

                <div class="message-bubble">
                  {#if message.is_unsent}
                    <em>This message was unsent</em>
                  {:else}
                    {#if message.content}
                      <p>{message.content}</p>
                    {/if}

                    {#if message.media && message.media.length > 0}
                      <div class="message-media-container">
                        {#each message.media as media (media.media_id)}
                          {#if media.media_type.startsWith("image")}
                            <div class="message-media-wrapper">
                              <img src={media.media_url} alt="Image" class="message-media-image" />
                            </div>
                          {:else if media.media_type.startsWith("video")}
                            <video controls class="message-media-video">
                              <source src={media.media_url} type={media.media_type}>
                              Your browser does not support the video tag.
                            </video>
                          {:else if media.media_type === "gif"}
                            <img src={media.media_url} alt="GIF" class="message-media-image" />
                          {/if}
                        {/each}
                      </div>
                    {/if}

                    <div class="message-timestamp">
                      {message.created_at ? formatChatTimestamp(message.created_at) : ""}
                    </div>
                  {/if}
                </div>

                {#if message.sender_id === user.user_id && !message.is_unsent && canUnsendMessage(message)}
                  <button type="button" aria-label="Unsend message" class="message-unsend-button" on:click={() => {
                    if (selectedConversation?.conversation_id) {
                      unsendMessage(message.message_id);
                    }
                  }}>
                    <svg viewBox="0 0 24 24" width="16" height="16">
                      <path d="M16 6V4.5C16 3.12 14.88 2 13.5 2h-3C9.11 2 8 3.12 8 4.5V6H3v2h1.06l.81 11.21C4.98 20.78 6.28 22 7.86 22h8.27c1.58 0 2.88-1.22 3-2.79L19.93 8H21V6h-5zm-6-1.5c0-.28.22-.5.5-.5h3c.27 0 .5.22.5.5V6h-4V4.5zm7.13 14.57c-.04.52-.47.93-1 .93H7.86c-.53 0-.96-.41-1-.93L6.07 8h11.85l-.79 11.07zM9 17v-6h2v6H9zm4 0v-6h2v6h-2z" fill="currentColor"></path>
                    </svg>
                  </button>
                {/if}
              </div>
            {/each}
          </div>
        {/if}
      </div>

      <div class="message-input-container">
        {#if errMessage !== ""}
          <Alert message={errMessage} type="error" on:close={() => errMessage = ""} />
        {/if}
        {#if showMediaPreview}
          <div class="media-preview-container">
            <button type="button" class="carousel-button prev-button" on:click={prevMedia}>‹</button>
            {#if isVideoFile(mediaTypes[currentMediaIndex])}
              <video controls class="media-preview-video">
                <source src={mediaPreviewUrls[currentMediaIndex]} type={mediaTypes[currentMediaIndex]}>
                Your browser does not support the video tag.
              </video>
            {:else if isGifFile(mediaTypes[currentMediaIndex])}
              <img src={mediaPreviewUrls[currentMediaIndex]} alt="GIF preview" class="media-preview-image" />
            {:else}
              <img src={mediaPreviewUrls[currentMediaIndex]} alt="Media preview" class="media-preview-image" />
            {/if}
            <button type="button" class="carousel-button next-button" on:click={nextMedia}>›</button>
            <button type="button" class="remove-media-button" on:click={() => removeMediaFile(currentMediaIndex)}>×</button>
          </div>
        {/if}
        <div class="message-toolbar">
          <button type="button" class="media-button" on:click={openMediaSelector}>
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <g><path d="M3 5.5C3 4.119 4.119 3 5.5 3h13C19.881 3 21 4.119 21 5.5v13c0 1.381-1.119 2.5-2.5 2.5h-13C4.119 21 3 19.881 3 18.5v-13zM5.5 5c-.276 0-.5.224-.5.5v9.086l3-3 3 3 5-5 3 3V5.5c0-.276-.224-.5-.5-.5h-13zM19 15.414l-3-3-5 5-3-3-3 3V18.5c0 .276.224.5.5.5h13c.276 0 .5-.224.5-.5v-3.086zM9.75 7C8.784 7 8 7.784 8 8.75s.784 1.75 1.75 1.75 1.75-.784 1.75-1.75S10.716 7 9.75 7z" fill="currentColor"></path></g>
            </svg>
          </button>
          <input
            type="file"
            multiple
            bind:this={fileInput}
            class="file-input"
            accept="image/*,video/*,.gif"
            on:change={handleFileChange}
          />
        </div>
        <textarea
          placeholder="Start a new message"
          bind:value={messageText}
          on:keydown={(e) => e.key === "Enter" && !e.shiftKey && (e.preventDefault(), sendMessage())}
        ></textarea>
        <button
          type="button"
          class="send-button"
          on:click={sendMessage}
          disabled={!messageText.trim() && mediaFiles.length === 0}
        >
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <g><path d="M2.504 21.866l.526-2.108C3.04 19.719 4 15.823 4 12s-.96-7.719-.97-7.757l-.527-2.109L22.236 12 2.504 21.866zM5.981 13c-.072 1.962-.34 3.833-.583 5.183L17.764 12 5.398 5.818c.242 1.349.51 3.221.583 5.182H10v2H5.981z" fill="currentColor"></path></g>
          </svg>
        </button>
      </div>
    {:else}
      <div class="select-conversation-prompt">
        <div class="empty-state-message">
          <svg viewBox="0 0 24 24" width="32" height="32" aria-hidden="true">
            <g><path d="M1.998 5.5c0-1.381 1.119-2.5 2.5-2.5h15c1.381 0 2.5 1.119 2.5 2.5v13c0 1.381-1.119 2.5-2.5 2.5h-15c-1.381 0-2.5-1.119-2.5-2.5v-13zm2.5-.5c-.276 0-.5.224-.5.5v2.764l8 3.638 8-3.636V5.5c0-.276-.224-.5-.5-.5h-15zm15.5 5.463l-8 3.636-8-3.638V18.5c0 .276.224.5.5.5h15c.276 0 .5-.224.5-.5v-8.037z" fill="currentColor"></path></g>
          </svg>
          <h3>Select a message</h3>
          <p>Choose from your existing conversations or start a new one</p>
          <button type="button" class="start-conversation-button" on:click={openNewMessageModal}>
            New message
          </button>
        </div>
      </div>
    {/if}
  </div>
</div>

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
    console.log("Conversation created with ID:", conversationId);
    messageAPI.getConversationById(conversationId).then(response => {
      if (response.success && response.data) {
        selectConversation(response.data);
      }
    });
  }}
/>

{#if showConversationInfoModal && selectedConversation}
<div class="modal-overlay" on:click={(e) => {
  if (e.target === e.currentTarget) toggleConversationInfoModal();
}}>
  <div class="modal-container conversation-info-modal">
    <div class="modal-header">
      <h2>Conversation Info</h2>
      <button type="button" class="modal-close-button" on:click={toggleConversationInfoModal}>×</button>
    </div>

    <div class="modal-body">
      <div class="conversation-info-section">
        <h3>Conversation Details</h3>
        <div class="conversation-type">
          <span class="label">Type:</span>
          <span>{selectedConversation.is_group ? "Group" : "Direct Message"}</span>
        </div>
        <div class="conversation-created">
          <span class="label">Created:</span>
          <span>{selectedConversation.created_at ? formatTimestamp(selectedConversation.created_at) : "Unknown"}</span>
        </div>
      </div>

      <div class="conversation-info-section">
        <h3>Participants ({selectedConversation.participants?.length || 0})</h3>
        <div class="participants-list">
          {#each selectedConversation.participants || [] as participant (participant.user_id)}
            <div class="participant-item">
              <div class="participant-avatar">
                {#if participant.profile_picture_url}
                  <img src={participant.profile_picture_url} alt="{participant.name}'s avatar" class="avatar-small" />
                {:else}
                  <div class="avatar-text-small">{participant.name?.slice(0, 1).toUpperCase() || "U"}</div>
                {/if}
              </div>
              <div class="participant-info">
                <div class="participant-name">
                  {participant.name}
                  {#if participant.is_verified}
                    <svg viewBox="0 0 24 24" aria-label="Verified account" class="verified-badge">
                      <g><path d="M22.5 12.5c0-1.58-.875-2.95-2.148-3.6.154-.435.238-.905.238-1.4 0-2.21-1.71-3.998-3.818-3.998-.47 0-.92.084-1.336.25C14.818 2.415 13.51 1.5 12 1.5s-2.816.917-3.437 2.25c-.415-.165-.866-.25-1.336-.25-2.11 0-3.818 1.79-3.818 4 0 .494.083.964.237 1.4-1.272.65-2.147 2.018-2.147 3.6 0 1.495.782 2.798 1.942 3.486-.02.17-.032.34-.032.514 0 2.21 1.708 4 3.818 4 .47 0 .92-.086 1.335-.25.62 1.334 1.926 2.25 3.437 2.25 1.512 0 2.818-.916 3.437-2.25.415.163.865.248 1.336.248 2.11 0 3.818-1.79 3.818-4 0-.174-.012-.344-.033-.513 1.158-.687 1.943-1.99 1.943-3.484zm-6.616-3.334l-4.334 6.5c-.145.217-.382.334-.625.334-.143 0-.288-.04-.416-.126l-.115-.094-2.415-2.415c-.293-.293-.293-.768 0-1.06s.768-.294 1.06 0l1.77 1.767 3.825-5.74c.23-.345.696-.436 1.04-.207.346.23.44.696.21 1.04z" fill="#1da1f2"></path></g>
                    </svg>
                  {/if}
                </div>
                <div class="participant-username">@{participant.username}</div>
              </div>

              {#if selectedConversation.is_group && participant.user_id !== user.user_id}
                <button
                  type="button"
                  class="remove-participant-button"
                  on:click={() => removeParticipant(participant.user_id)}
                >
                  Remove
                </button>
              {/if}
            </div>
          {/each}
        </div>

        {#if selectedConversation.is_group}
          <button type="button" class="add-participant-button" on:click={() => showInviteParticipantModal = true}>
            Add People
          </button>
        {/if}
      </div>

      <div class="conversation-info-section danger-zone">
        <h3>Danger Zone</h3>
        <button type="button" class="delete-conversation-button" on:click={() => showDeleteConfirmModal = true}>
          Delete Conversation
        </button>
      </div>
    </div>
  </div>
</div>
{/if}

{#if showDeleteConfirmModal}
<div class="modal-overlay">
  <div class="modal-container delete-confirm-modal">
    <div class="modal-header">
      <h2>Delete Conversation</h2>
      <button type="button" class="modal-close-button" on:click={() => showDeleteConfirmModal = false}>×</button>
    </div>

    <div class="modal-body">
      <p>Are you sure you want to delete this conversation? This action cannot be undone.</p>
    </div>

    <div class="modal-footer">
      <button type="button" class="cancel-button" on:click={() => showDeleteConfirmModal = false}>
        Cancel
      </button>
      <button type="button" class="delete-button" on:click={deleteConversation}>
        Delete
      </button>
    </div>
  </div>
</div>
{/if}

<style>
  :global(.light-theme) {
    --bg-primary: #ffffff;
    --bg-secondary: #f7f9f9;
    --bg-tertiary: #eff3f4;
    --text-primary: #0f1419;
    --text-secondary: #536471;
    --text-tertiary: #8899a6;
    --border-color: #eff3f4;
    --hover-bg: rgba(15, 20, 25, 0.1);
    --accent-color: #1da1f2;
    --accent-hover: #1a8cd8;
    --incoming-message: #f7f9f9;
    --outgoing-message: #defce9;
  }

  :global(.dark-theme) {
    --bg-primary: #000000;
    --bg-secondary: #16181c;
    --bg-tertiary: #202327;
    --text-primary: #f7f9f9;
    --text-secondary: #8899a6;
    --text-tertiary: #6e767d;
    --border-color: #2f3336;
    --hover-bg: rgba(239, 243, 244, 0.1);
    --accent-color: #1da1f2;
    --accent-hover: #1a8cd8;
    --incoming-message: #2f3336;
    --outgoing-message: #00573f;
  }

  .main-content {
    flex: 1;
    display: flex;
    min-width: 0;
  }

  .conversations-column {
    width: 380px;
    border-right: 1px solid var(--border-color);
    display: flex;
    flex-direction: column;
    height: 100vh;
    flex-shrink: 0;
  }

  .messages-column {
    flex: 1;
    display: flex;
    flex-direction: column;
    height: 100vh;
    position: relative;
    min-width: 0;
  }

  .header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 0 16px;
    height: 53px;
    border-bottom: 1px solid var(--border-color);
    position: sticky;
    top: 0;
    background-color: var(--bg-primary);
    z-index: 10;
  }

  .header h1 {
    font-size: 20px;
    font-weight: 800;
    margin: 0;
  }

  .header-icons {
    display: flex;
  }

  .icon-button {
    background: none;
    border: none;
    cursor: pointer;
    width: 34px;
    height: 34px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .icon-button:hover {
    background-color: var(--hover-bg);
  }

  .icon-button svg {
    width: 20px;
    height: 20px;
    fill: var(--text-primary);
  }

  .compose-button svg {
    width: 24px;
    height: 24px;
    color: var(--accent-color);
  }

  .conversations-view {
    flex: 1;
    overflow-y: auto;
  }

  .thread-header {
    display: flex;
    align-items: center;
    padding: 12px 16px;
    height: 53px;
    border-bottom: 1px solid var(--border-color);
    background-color: var(--bg-primary);
  }

  .thread-info {
    display: flex;
    flex-direction: column;
  }

  .thread-name {
    font-weight: 700;
    font-size: 16px;
  }

  .thread-handle {
    color: var(--text-secondary);
    font-size: 14px;
  }

  .header-actions {
    display: flex;
    align-items: center;
    margin-left: auto;
    gap: 8px;
  }

  .connection-status {
    padding: 4px 8px;
    border-radius: 12px;
    font-size: 12px;
    font-weight: 700;
  }

  .connection-status.connected {
    background-color: #4CAF50;
    color: white;
  }

  .connection-status.disconnected {
    background-color: #F44336;
    color: white;
  }

  .message-search-container {
    display: flex;
    align-items: center;
    padding: 8px 16px;
    border-bottom: 1px solid var(--border-color);
    background-color: var(--bg-primary);
  }

  .search-icon {
    width: 20px;
    height: 20px;
    margin-right: 8px;
    fill: var(--text-secondary);
  }

  .message-search-container input {
    flex: 1;
    border: none;
    outline: none;
    background: transparent;
    color: var(--text-primary);
    font-size: 16px;
  }

  .messages-container {
    flex: 1;
    display: flex;
    flex-direction: column;
    overflow-y: auto;
    padding: 16px;
    padding-bottom: 130px;
  }

  .no-messages, .loading-spinner {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    height: 200px;
    color: var(--text-secondary);
    text-align: center;
    padding: 20px;
  }

  .messages-list-container {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .message-item {
    display: flex;
    align-items: flex-end;
    gap: 8px;
    max-width: 85%;
    position: relative;
  }

  .message-item.incoming {
    align-self: flex-start;
  }

  .message-item.outgoing {
    align-self: flex-end;
    flex-direction: row-reverse;
  }

  .message-avatar {
    width: 32px;
    height: 32px;
    flex-shrink: 0;
  }

  .avatar-small, .avatar-text-small {
    width: 32px;
    height: 32px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    background-color: var(--accent-color);
    color: white;
    font-weight: bold;
    font-size: 14px;
  }

  .message-bubble {
    background-color: var(--incoming-message);
    padding: 12px;
    border-radius: 16px;
    max-width: 100%;
    word-wrap: break-word;
    position: relative;
  }

  .message-item.outgoing .message-bubble {
    background-color: var(--outgoing-message);
  }

  .message-bubble p {
    margin: 0;
    color: var(--text-primary);
  }

  .message-bubble em {
    color: var(--text-secondary);
    font-style: italic;
    font-size: 14px;
  }

  .message-timestamp {
    font-size: 12px;
    color: var(--text-secondary);
    margin-top: 4px;
  }

  .message-unsend-button {
    position: absolute;
    top: -8px;
    right: -8px;
    width: 24px;
    height: 24px;
    border-radius: 50%;
    background-color: var(--bg-tertiary);
    border: none;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    opacity: 1;
    transition: opacity 0.2s;
  }

  .message-item:hover .message-unsend-button {
    opacity: 1;
  }

  .message-media-container {
    margin-top: 8px;
    max-width: 300px;
  }

  .message-media-wrapper {
    display: flex;
    justify-content: center;
    align-items: center;
  }

  .message-media-image {
    width: 100%;
    max-width: 300px;
    border-radius: 8px;
    cursor: pointer;
  }

  .message-media-video {
    width: 100%;
    max-width: 300px;
    border-radius: 8px;
  }

  .message-input-container {
    position: sticky;
    bottom: 0;
    left: 0;
    right: 0;
    padding: 16px;
    background-color: var(--bg-primary);
    border-top: 1px solid var(--border-color);
    display: flex;
    flex-direction: column;
    z-index: 10;
  }

  .media-preview-container {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    margin-bottom: 16px;
    position: relative;
    background-color: var(--bg-secondary);
    border-radius: 16px;
    padding: 16px;
    width: 100%;
    min-height: 200px;
    overflow: hidden;
  }

  .media-preview-image, .media-preview-video {
    max-width: 100%;
    max-height: 300px;
    border-radius: 8px;
    object-fit: contain;
  }

  .carousel-button {
    background: rgba(0, 0, 0, 0.3);
    border: none;
    color: white;
    font-size: 24px;
    font-weight: bold;
    cursor: pointer;
    padding: 8px 12px;
    line-height: 1;
    position: absolute;
    top: 50%;
    transform: translateY(-50%);
    z-index: 1;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    text-align: center;
    transition: background 0.2s;
  }

  .carousel-button:hover {
    background: rgba(0, 0, 0, 0.6);
  }

  .prev-button {
    left: 8px;
  }

  .next-button {
    right: 8px;
  }

  .remove-media-button {
    position: absolute;
    top: 8px;
    right: 8px;
    background: rgba(0, 0, 0, 0.6);
    border: none;
    color: white;
    font-size: 18px;
    font-weight: bold;
    cursor: pointer;
    padding: 0;
    line-height: 1;
    border-radius: 50%;
    width: 28px;
    height: 28px;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: background 0.2s;
  }

  .remove-media-button:hover {
    background: rgba(0, 0, 0, 0.8);
  }

  .message-toolbar {
    display: flex;
    margin-bottom: 8px;
  }

  .media-button {
    background: none;
    border: none;
    cursor: pointer;
    padding: 8px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .media-button svg {
    width: 24px;
    height: 24px;
    fill: var(--accent-color);
    color: var(--accent-color);

  }

  .file-input {
    display: none;
  }

  textarea {
    width: 100%;
    min-height: 80px;
    border: none;
    resize: none;
    background-color: var(--bg-secondary);
    border-radius: 16px;
    padding: 12px;
    color: var(--text-primary);
    font-size: 16px;
    outline: none;
    margin-bottom: 8px;
  }

  .send-button {
    align-self: flex-end;
    background-color: var(--accent-color);
    color: white;
    border: none;
    border-radius: 50%;
    width: 40px;
    height: 40px;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
  }

  .send-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .send-button svg {
    width: 20px;
    height: 20px;
    fill: white;
  }

  .select-conversation-prompt {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .empty-state-message {
    text-align: center;
    color: var(--text-secondary);
    padding: 20px;
    max-width: 320px;
  }

  .empty-state-message svg {
    margin-bottom: 16px;
    fill: var(--text-secondary);
  }

  .empty-state-message h3 {
    margin: 0 0 8px;
    font-size: 20px;
    color: var(--text-primary);
  }

  .empty-state-message p {
    margin: 0 0 20px;
    line-height: 1.5;
  }

  .start-conversation-button {
    margin-top: 16px;
    padding: 10px 16px;
    background-color: var(--accent-color);
    color: white;
    border: none;
    border-radius: 9999px;
    cursor: pointer;
    font-weight: 600;
    font-size: 14px;
    transition: background-color 0.2s;
  }

  .start-conversation-button:hover {
    background-color: var(--accent-hover);
  }

  .modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: rgba(0, 0, 0, 0.6);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 100;
  }

  .modal-container {
    background-color: var(--bg-primary);
    border-radius: 16px;
    width: 100%;
    max-width: 600px;
    max-height: 90vh;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .modal-header h2 {
    font-size: 20px;
    margin: 0;
  }

  .modal-close-button {
    background: none;
    border: none;
    font-size: 24px;
    cursor: pointer;
    color: var(--text-primary);
  }

  .modal-body {
    flex: 1;
    overflow-y: auto;
    padding: 16px;
  }

  .modal-footer {
    padding: 16px;
    border-top: 1px solid var(--border-color);
    display: flex;
    justify-content: flex-end;
  }

  .next-button {
    background-color: var(--accent-color);
    color: white;
    border: none;
    border-radius: 9999px;
    padding: 8px 16px;
    font-weight: 700;
    cursor: pointer;
  }

  .next-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .new-message-to {
    display: flex;
    margin-bottom: 16px;
  }

  .to-label {
    margin-right: 8px;
    padding-top: 8px;
    font-weight: 600;
  }

  .selected-users-container {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    flex: 1;
  }

  .selected-users-container input {
    border: none;
    outline: none;
    background: transparent;
    flex: 1;
    min-width: 100px;
    padding: 8px 0;
    color: var(--text-primary);
  }

  .selected-user-chip {
    background-color: var(--accent-color);
    color: white;
    border-radius: 16px;
    padding: 4px 12px;
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 14px;
  }

  .remove-user-button {
    background: none;
    border: none;
    color: white;
    font-size: 16px;
    cursor: pointer;
    padding: 0;
    line-height: 1;
  }

  .search-results {
    margin-top: 16px;
    max-height: 300px;
    overflow-y: auto;
  }

  .search-loading {
    padding: 16px;
    text-align: center;
    color: var(--text-secondary);
  }

  .search-result-item {
    display: flex;
    align-items: center;
    padding: 12px;
    cursor: pointer;
    border-radius: 8px;
    transition: background-color 0.2s;
  }

  .search-result-item:hover {
    background-color: var(--bg-secondary);
  }

  .result-avatar {
    margin-right: 12px;
  }

  .result-info {
    flex: 1;
  }

  .result-name {
    font-weight: 600;
  }

  .result-username {
    color: var(--text-secondary);
    font-size: 14px;
  }

  .conversation-info-modal .conversation-info-section {
    margin-bottom: 16px;
  }

  .conversation-info-modal .conversation-info-section h3 {
    margin-bottom: 8px;
    font-size: 16px;
    font-weight: 600;
  }

  .conversation-info-modal .conversation-type,
  .conversation-info-modal .conversation-created {
    display: flex;
    gap: 8px;
    font-size: 14px;
  }

  .conversation-info-modal .conversation-type .label,
  .conversation-info-modal .conversation-created .label {
    font-weight: 600;
  }

  .conversation-info-modal .participants-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .conversation-info-modal .participant-item {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 8px;
    border-radius: 8px;
    background-color: var(--bg-secondary);
  }

  .conversation-info-modal .participant-avatar {
    width: 32px;
    height: 32px;
  }

  .conversation-info-modal .participant-info {
    flex: 1;
  }

  .conversation-info-modal .participant-name {
    font-weight: 600;
    display: flex;
    align-items: center;
    gap: 4px;
  }

  .conversation-info-modal .participant-username {
    color: var(--text-secondary);
    font-size: 14px;
  }

  .conversation-info-modal .remove-participant-button {
    background: none;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
    font-size: 14px;
  }

  .conversation-info-modal .add-participant-button {
    margin-top: 8px;
    padding: 8px 16px;
    background-color: var(--accent-color);
    color: white;
    border: none;
    border-radius: 9999px;
    cursor: pointer;
    font-weight: 600;
    font-size: 14px;
    transition: background-color 0.2s;
  }

  .conversation-info-modal .add-participant-button:hover {
    background-color: var(--accent-hover);
  }

  .conversation-info-modal .danger-zone {
    margin-top: 16px;
  }

  .conversation-info-modal .delete-conversation-button {
    margin-top: 8px;
    padding: 8px 16px;
    background-color: #F44336;
    color: white;
    border: none;
    border-radius: 9999px;
    cursor: pointer;
    font-weight: 600;
    font-size: 14px;
    transition: background-color 0.2s;
  }

  .conversation-info-modal .delete-conversation-button:hover {
    background-color: #D32F2F;
  }

  .delete-confirm-modal .modal-body {
    text-align: center;
    font-size: 16px;
    color: var(--text-primary);
  }

  .delete-confirm-modal .modal-footer {
    display: flex;
    justify-content: space-between;
  }

  .delete-confirm-modal .cancel-button {
    padding: 8px 16px;
    background-color: var(--bg-secondary);
    color: var(--text-primary);
    border: none;
    border-radius: 9999px;
    cursor: pointer;
    font-weight: 600;
    font-size: 14px;
    transition: background-color 0.2s;
  }

  .delete-confirm-modal .cancel-button:hover {
    background-color: var(--hover-bg);
  }

  .delete-confirm-modal .delete-button {
    padding: 8px 16px;
    background-color: #F44336;
    color: white;
    border: none;
    border-radius: 9999px;
    cursor: pointer;
    font-weight: 600;
    font-size: 14px;
    transition: background-color 0.2s;
  }

  .delete-confirm-modal .delete-button:hover {
    background-color: #D32F2F;
  }

  @media (max-width: 1200px) {
    .conversations-column {
      width: 320px;
    }
  }

  @media (max-width: 768px) {
    .conversations-column, .messages-column {
      width: 100%;
      position: absolute;
      left: 0;
      top: 0;
    }

    .conversations-column {
      z-index: 5;
      transform: translateX(0);
      transition: transform 0.3s ease;
    }

    .messages-column {
      z-index: 1;
    }
  }
</style>
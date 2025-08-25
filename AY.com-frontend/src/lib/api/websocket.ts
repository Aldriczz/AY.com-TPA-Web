import { writable, get } from "svelte/store";
import type { Message, Conversation } from "../interface/interfaces";
import { auth } from "./auth";
import { messageAPI } from "./message";

export const connected = writable<boolean>(false);
export const messageStore = writable<Message[]>([]);
export const conversationsStore = writable<Conversation[]>([]);
export const activeConversation = writable<string | null>(null);
export const webSocketErrMessage = writable<string | null>(null);

interface MessageEvent {
  type: string;
  data: any;
}

class WebSocketService {
  private socket: WebSocket | null = null;
  private reconnectAttempts = 0;
  private maxReconnectAttempts = 5;
  private reconnectDelay = 3000;
  private baseUrl: string;
  private apiUrl: string;
  private userId: string = "";

  constructor(baseUrl: string, apiUrl: string) {
    this.baseUrl = baseUrl;
    this.apiUrl = apiUrl;
  }

  connect(userId: string): void {
    this.userId = userId;

    if (this.socket && this.socket.readyState === WebSocket.OPEN) {
      connected.set(true);
      return;
    }

    const token = auth.getToken();
    if (!token) {
      return;
    }

    try {
      this.validateAuth().then(isValid => {
        if (!isValid) {
          console.error("Authentication failed, cannot connect to WebSocket");
          return;
        }
        console.log("WEBSOCKET USERID: ", userId);
        const protocol = "ws:";
        const host = "localhost:8080";
        const wsUrl = `${protocol}//${host}/api/v1/ws?userId=${userId}&token=${encodeURIComponent(token)}`;

        this.socket = new WebSocket(wsUrl);

        this.socket.onopen = () => {
          connected.set(true);
          console.log("WebSocket connection established");
          this.reconnectAttempts = 0;
        };

        this.socket.onmessage = (event) => {
            const parsedData: MessageEvent = JSON.parse(event.data);
            this.handleMessage(parsedData);
        };
        this.socket.onclose = (event) => {
          connected.set(false);

          if (event.code === 1000) {
            console.log("WebSocket closed normally");
          } else {
            this.attemptReconnect(userId);
          }
        };

        this.socket.onerror = (error) => {
          console.error("WebSocket error:", error);
        };
      });
    } catch (error) {
      console.error("Failed to create WebSocket connection:", error);
      this.attemptReconnect(userId);
    }
  }

  private async validateAuth(): Promise<boolean> {
    try {
      const result = await auth.verifyToken();
      return result;
    } catch (error) {
      console.error("Auth validation failed:", error);
      return false;
    }
  }
  private attemptReconnect(userId: string): void {
    if (this.reconnectAttempts < this.maxReconnectAttempts) {
      this.reconnectAttempts++;

      setTimeout(() => {
        this.connect(userId);
      }, this.reconnectDelay);
    } else {
      console.error("Max reconnection attempts reached");
    }
  }

  private handleMessage(event: MessageEvent): void {
    console.log("Processing WebSocket message:", event.type);

    switch (event.type) {
      case "new_message":
        this.handleNewMessage(event.data);
        break;
      case "message_unsent":
        this.handleMessageUnsent(event.data);
        break;
      case "conversation_updated":
        this.handleConversationUpdated(event.data);
        break;
      case "conversations_list":
        this.handleConversationsList(event.data);
        break;
      case "messages_history":
        this.handleMessagesHistory(event.data);
        break;
      case "error":
        this.handleError(event.data);
        break;
      default:
        console.log("Unhandled message type:", event.type);
    }
  }

  private handleMessagesHistory(messages: Message[] | null): void {
    if (messages && Array.isArray(messages)) {
      messageStore.set(messages);
    } else {
      messageStore.set([]);
    }
  }

  private handleError(data: { message: string }): void {
    console.log("WebSocket error:", data.message);
    webSocketErrMessage.set(data.message);
  }


  private handleNewMessage(message: Message): void {
    console.log("New message received:", message);

    const currentActiveConversation = get(activeConversation);
    console.log("Current active conversation:", currentActiveConversation);

    if (currentActiveConversation && message.conversation_id === currentActiveConversation) {
      messageStore.update(messages => {
        const exists = messages.some(msg => msg.message_id === message.message_id);
        if (!exists) {
          return [...messages, message];
        }
        return messages;
      });
    }
    console.log("Message store after new message:", get(messageStore));
    this.updateConversationWithLatestMessage(message);
  }

  private handleMessageUnsent(data: { message_id: string }): void {
    messageStore.update(messages =>
      messages.map(msg =>
        msg.message_id === data.message_id
          ? { ...msg, is_unsent: true }
          : msg
      )
    );
  }

  private updateConversationWithLatestMessage(message: Message): void {
    conversationsStore.update(conversations => {
      const conversationIndex = conversations.findIndex(
        conv => conv.conversation_id === message.conversation_id
      );

      if (conversationIndex > -1) {
        const updatedConversations = [...conversations];
        updatedConversations[conversationIndex] = {
          ...updatedConversations[conversationIndex],
          last_message: message
        };

        const conversation = updatedConversations.splice(conversationIndex, 1)[0];
        return [conversation, ...updatedConversations];
      }

      return conversations;
    });
  }

  private handleConversationUpdated(conversation: Conversation): void {
    conversationsStore.update(conversations => {
      const existingIndex = conversations.findIndex(
        conv => conv.conversation_id === conversation.conversation_id
      );

      if (existingIndex > -1) {
        const updatedConversations = [...conversations];
        updatedConversations[existingIndex] = conversation;
        return updatedConversations;
      } else {
        return [conversation, ...conversations];
      }
    });
  }

  private handleConversationsList(data: { conversations: Conversation[] }): void {
    if (data.conversations) {
      conversationsStore.set(data.conversations);
    }
  }

  sendMessage(conversationId: string, content: string, mediaFiles?: File[]): void {
    if (mediaFiles && mediaFiles.length > 0) {
        messageAPI.sendMessage(conversationId, content, mediaFiles).then((response) => {
          if (response.success && response.data) {
            this.handleNewMessage(response.data);
          }
        }).catch(error => {
          console.error("Failed to send message with media via HTTP API:", error);
        });
      return;
    }

    if (!this.socket || this.socket.readyState !== WebSocket.OPEN) {
      return;
    }
    console.log("Sending message via WebSocket:", content);
    console.log("Sending message via CONVID:", conversationId);
    const message = {
      type: "send_message",
      data: {
        conversation_id: conversationId,
        content: content
      }
    };

    this.socket.send(JSON.stringify(message));
  }

  joinConversation(conversationId: string): void {
    activeConversation.set(conversationId);

    if (!this.socket || this.socket.readyState !== WebSocket.OPEN) {
      return;
    }

    const message = {
      type: "join_conversation",
      data: {
        conversation_id: conversationId
      }
    };

    this.socket.send(JSON.stringify(message));
  }

  leaveConversation(conversationId: string): void {
    if (!this.socket || this.socket.readyState !== WebSocket.OPEN) {
      return;
    }

    const message = {
      type: "leave_conversation",
      data: {
        conversation_id: conversationId
      }
    };

    this.socket.send(JSON.stringify(message));
  }

  unsendMessage(messageId: string): void {
    if (!this.socket || this.socket.readyState !== WebSocket.OPEN) {
      return;
    }

    const message = {
      type: "unsend_message",
      data: {
        message_id: messageId
      }
    };

    this.socket.send(JSON.stringify(message));
  }

  disconnect(): void {
    if (this.socket) {
      this.socket.close();
      this.socket = null;
      connected.set(false);
    }
  }
}

export const websocketService = new WebSocketService(
  "ws://localhost:8080/api/v1/ws",
  "http://localhost:8080/api/v1"
);
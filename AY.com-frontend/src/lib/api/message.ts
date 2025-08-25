import type { ResponseFormat } from "../../utils/payload";
import { fetchAPI } from "./api";

export const messageAPI = {
    async getConversations() {
        const response = await fetchAPI<ResponseFormat>("/message/conversations", {
            method: "GET",
            requiresAuth: true,
        });
        console.log(response);
        return response;
    },

    async getConversationById(conversationId: string) {
        const response = await fetchAPI<ResponseFormat>(`/message/conversation/${conversationId}`, {
            method: "GET",
            requiresAuth: true,
        });
            return response;
    },

    async createConversation(
        userIds: string[],
        isGroup: boolean = false,
    ): Promise<ResponseFormat> {
        console.log(userIds);
        const response = await fetchAPI<ResponseFormat>("/message/conversation", {
            method: "POST",
            requiresAuth: true,
            body: {
                participant_ids: userIds,
                is_group: isGroup,
            }
        });
        return response;
    },

    async addParticipant(conversationId: string, userId: string) {
        const response = await fetchAPI<ResponseFormat>("/message/conversation/participant/add", {
            method: "POST",
            requiresAuth: true,
            body: {
                conversation_id: conversationId,
                user_id: userId
            }
        });
        return response;
    },

    async removeParticipant(conversationId: string, userId: string) {
        const response = await fetchAPI<ResponseFormat>("/message/conversation/participant/remove", {
            method: "POST",
            requiresAuth: true,
            body: {
                conversation_id: conversationId,
                user_id: userId
            }
        });
        return response;
    },

    async getMessages(conversationId: string) {
        const response = await fetchAPI<ResponseFormat>(`/message/conversation/${conversationId}/messages`, {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },

    async sendMessage(
        conversationId: string,
        content: string,
        mediaFiles: File[] = []
    ) {
        const formData = new FormData();
        formData.append("conversationId", conversationId);
        formData.append("content", content);

        if (mediaFiles.length > 0) {
            mediaFiles.forEach(file => {
                if (file.type.startsWith("image/")) {
                    formData.append("images", file);
                } else if (file.type.startsWith("video/")) {
                    formData.append("videos", file);
                } else if (file.type === "image/gif") {
                    formData.append("gifs", file);
                }
            });
        }

        const response = await fetchAPI<ResponseFormat>("/message/send", {
            method: "POST",
            requiresAuth: true,
            body: formData
        });
        return response;
    },

    async sendMessageWithMedia(
        conversationId: string,
        formData: FormData
    ) {
        if (!formData.has("conversationId")) {
            formData.append("conversationId", conversationId);
        }

        const response = await fetchAPI<ResponseFormat>("/message/send", {
            method: "POST",
            requiresAuth: true,
            body: formData,
        });
        return response;
    },

    async unsendMessage(messageId: string) {
        const response = await fetchAPI<ResponseFormat>(`/message/${messageId}/unsend`, {
            method: "PUT",
            requiresAuth: true,
        });
        return response;
    },

    async deleteConversation(conversationId: string) {
        const response = await fetchAPI<ResponseFormat>(`/message/conversation/${conversationId}`, {
            method: "DELETE",
            requiresAuth: true,
        });
        return response;
    }
};
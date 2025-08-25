import type { ResponseFormat } from "../../utils/payload";
import { fetchAPI } from "./api";

export const thread = {
    async getPopularHashtags() {
        const response = await fetchAPI<ResponseFormat>("/thread/hashtags/popular", {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },

    async searchThreads(query: string, page: number = 1, pageSize: number = 10) {
        const response = await fetchAPI<ResponseFormat>(`/thread/paginated?q=${encodeURIComponent(query)}&page=${page}&pageSize=${pageSize}`, {
            method: "GET",
            requiresAuth: true,
        });
        console.log("Search threads response", response);
        return response;
    },

    async getAllThreads(){
        const response = await fetchAPI<ResponseFormat>("/thread", {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },

    async getAllThreadsReplies(userId: string){
        const response = await fetchAPI<ResponseFormat>(`/thread/allReplies/${userId}`, {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },

    async getPaginatedThreads(page: number, pageSize: number = 5, options?: {
        parentThreadId?: string,
        communityId?: string
    }){
        let url = `/thread/paginated?page=${page}&pageSize=${pageSize}`;

        if (options?.parentThreadId) {
            url += `&parentThreadId=${options.parentThreadId}`;
        }

        if (options?.communityId) {
            url += `&communityId=${options.communityId}`;
        }

        const response = await fetchAPI<ResponseFormat>(url, {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },

    async getThreadById(threadId : string){
        const response = await fetchAPI<ResponseFormat>(`/thread/${threadId}`, {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },

    async getThreadsByUserId(userId : string){
        const response = await fetchAPI<ResponseFormat>(`/thread/usId/${userId}`, {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },

    async getThreadsReplies(parentThreadId : string){
        const response = await fetchAPI<ResponseFormat>(`/thread/parent/${parentThreadId}`, {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },

    async createThread(formData: FormData) {
        return await fetchAPI<ResponseFormat>("/thread", {
            method: "POST",
            body: formData,
            requiresAuth: true,
        });
    },

    async createThreadWithMedia(
        content: string,
        userId: string,
        mediaFiles: {
            images?: File[],
            videos?: File[],
            gifs?: File[]
        } = {},
        options: {
            isScheduled?: boolean,
            scheduledAt?: Date,
            replyPermission?: string,
            parentThreadId?: string,
            communityId?: string,
            isAdvertisement?: boolean,
            categoryIds?: string[];
        } = {}
    ) {
        const formData = new FormData();
        formData.append("content", content);
        formData.append("userId", userId);

        if (options.isScheduled !== undefined) {
            formData.append("isScheduled", options.isScheduled.toString());
        }

        if (options.scheduledAt) {
            // formData.append("scheduledAt", options.scheduledAt.toISOString());
        }

        if (options.replyPermission) {
            formData.append("replyPermission", options.replyPermission);
        }

        if (options.parentThreadId) {
            formData.append("parentThreadId", options.parentThreadId);
        }

        if (options.communityId) {
            formData.append("communityId", options.communityId);
        }

        if (options.isAdvertisement !== undefined) {
            formData.append("isAdvertisement", options.isAdvertisement.toString());
        }

        // Add multiple category IDs
        if (options.categoryIds && options.categoryIds.length > 0) {
            options.categoryIds.forEach(categoryId => {
                formData.append("categoryIds", categoryId);
            });
        }

        if (mediaFiles.images && mediaFiles.images.length > 0) {
            mediaFiles.images.forEach(image => {
                formData.append("images", image);
            });
        }

        if (mediaFiles.videos && mediaFiles.videos.length > 0) {
            mediaFiles.videos.forEach(video => {
                formData.append("videos", video);
            });
        }

        if (mediaFiles.gifs && mediaFiles.gifs.length > 0) {
            mediaFiles.gifs.forEach(gif => {
                formData.append("gifs", gif);
            });
        }

        return this.createThread(formData);
    },

    async likeThread(threadId: string, userId: string, userThreadId : string) {
        const response = await fetchAPI<ResponseFormat>("/thread/like", {
            method: "POST",
            requiresAuth: true,
            body: {
                thread_id : threadId,
                user_id : userId,
                user_thread_id : userThreadId
            },
        });
        return response;
    },

    async retweetThread(threadId: string, userId: string | null, userThreadId : string) {
        const response = await fetchAPI<ResponseFormat>("/thread/retweet", {
            method: "POST",
            requiresAuth: true,
            body: {
                thread_id : threadId,
                user_id : userId,
                user_thread_id : userThreadId
            },
        });
        return response;
    },

    async bookmarkThread(threadId: string, userId: string) {
        const response = await fetchAPI<ResponseFormat>("/thread/bookmark", {
            method: "POST",
            requiresAuth: true,
            body: {
                thread_id: threadId,
                user_id: userId
            },
        });
        return response;
    },

    async getBookmarkThreads(userId: string) {
        const response = await fetchAPI<ResponseFormat>(`/thread/bookmark/${userId}`, {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },

    async getFollowingThreads(page: number, pageSize: number = 5) {
        const response = await fetchAPI<ResponseFormat>(`/thread/following?page=${page}&pageSize=${pageSize}`, {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },

    async deleteThread(threadId: string, userId: string) {
        try {
            const response = await fetchAPI<ResponseFormat>(`/thread/${threadId}`, {
                method: "DELETE",
                requiresAuth: true,
                body: {
                    thread_id: threadId,
                    user_id: userId
                }
            });
            return response;
        } catch (error) {
            return {
                success: false,
                message: error instanceof Error ? error.message : "Failed to delete thread",
                data: null
            };
        }
    },
    async getThreadsByCommunityId(communityId: string, orderBy : string) {
        const response = await fetchAPI<ResponseFormat>(`/thread/community/${communityId}?orderBy=${orderBy}`, {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },
    async pinThread(threadId: string, lastPinId?: string | null) {
        if (!threadId) {
            return {
                success: false,
                message: "Thread ID cannot be empty",
                data: null
            };
        }

        const response = await fetchAPI<ResponseFormat>("/thread/pinThread", {
            method: "POST",
            requiresAuth: true,
            body: {
                thread_id: threadId,
                last_pin: lastPinId || ""
            },
        });
        return response;
    },
    async getLiketThreads(userId: string) {
        const response = await fetchAPI<ResponseFormat>(`/thread/likedThreads/${userId}`, {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    }
};
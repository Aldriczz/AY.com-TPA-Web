import type { ResponseFormat } from "../../utils/payload";
import { fetchAPI } from "./api";

export const userAPI = {
    async searchUsers(query: string, page: number = 1, pageSize: number = 10) {
        const response = await fetchAPI<ResponseFormat>(`/user/paginated?q=${encodeURIComponent(query)}&page=${page}&pageSize=${pageSize}`, {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },

    async getAllUsers() {
        const response = await fetchAPI<ResponseFormat>("/user", {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },
    async getTopThreeUsersByFollowers() {
        const response = await fetchAPI<ResponseFormat>("/user/topUsers", {
            method: "GET",
            requiresAuth: true,
        });
        console.log("getTopThreeUsersByFollowers response", response);
        return response;
    },
    async getUserById(id: string) {
        const response = await fetchAPI<ResponseFormat>(`/user/${id}`, {
            method: "GET",
            requiresAuth: true,
        });
        console.log("getUserById response", response);
        return response;
    },

    async updateUser(
        formData : FormData,
        id: string,
    ) {
        const response = await fetchAPI<ResponseFormat>(`/user/${id}`, {
            method: "PUT",
            requiresAuth: true,
            body: formData,
        });
        return response;
    },

    async followUser(currentUserId: string, userIdToFollow: string) {
        const response = await fetchAPI<ResponseFormat>("/user/follow", {
            method: "POST",
            requiresAuth: true,
            body: {
                followerId: currentUserId,
                followingId: userIdToFollow,
            },
        });
        console.log("followUser response", response);
        return response;
    },

    async blockUser(currentUserId: string, userIdToBlock: string) {
        const response = await fetchAPI<ResponseFormat>("/user/block", {
            method: "POST",
            requiresAuth: true,
            body: {
                user_id: currentUserId,
                blocked_user_id: userIdToBlock,
            },
        });
        return response;
    },
    async reportUser(currentUserId: string, userIdToReport: string, reason: string) {
        const response = await fetchAPI<ResponseFormat>("/user/report", {
            method: "POST",
            requiresAuth: true,
            body: {
                reporter_id: currentUserId,
                reported_user_id: userIdToReport,
                reason: reason,
            },
        });
        return response;
    },
    async getReportedUsers() {
        const response = await fetchAPI<ResponseFormat>("/user/reported", {
            method: "GET",
            requiresAuth: true,
        });
        console.log("getReportedUsers response", response);
        return response;
    },
    async rejectReportedUserRequest(requestId : string) {
        const response = await fetchAPI<ResponseFormat>("/user/report/reject", {
            method: "POST",
            requiresAuth: true,
            body: {
                report_id : requestId,
            }
        });
        return response;
    },
    async acceptReportedUserRequest(requestId : string) {
        const response = await fetchAPI<ResponseFormat>("/user/report/accept", {
            method: "POST",
            requiresAuth: true,
            body: {
                report_id : requestId,
            }
        });
        return response;
    },
    async banUser(currentUserId: string, userIdToBan: string) {
        const response = await fetchAPI<ResponseFormat>("/user/ban", {
            method: "POST",
            requiresAuth: true,
            body: {
                requester_id: currentUserId,
                user_id: userIdToBan,
            },
        });
        return response;
    },
    async unbanUser(currentUserId: string, userIdToUnBan: string) {
        const response = await fetchAPI<ResponseFormat>("/user/unban", {
            method: "POST",
            requiresAuth: true,
            body: {
                requester_id: currentUserId,
                user_id: userIdToUnBan,
            },
        });
        return response;
    },
    async getBlockedUsers(userId : string) {
        const response = await fetchAPI<ResponseFormat>(`/user/blocked/${userId}`, {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },

    async unblockUser(currentUserId: string, blockedUserId: string) {
        const response = await fetchAPI<ResponseFormat>("/user/unblock", {
            method: "POST",
            requiresAuth: true,
            body: {
                user_id: currentUserId,
                blocked_user_id: blockedUserId,
            },
        });
        return response;
    },

    async getUserPreferences(userId: string) {
        const response = await fetchAPI<ResponseFormat>(`/user/${userId}/preferences`, {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },
    async updateUserPreferences(userId: string, preferences: {font_size?: string, font_color?: string}) {
        const response = await fetchAPI<ResponseFormat>(`/user/${userId}/preferences`, {
            method: "PUT",
            requiresAuth: true,
            body: preferences
        });
        return response;
    },
    async getPremiumRequests() {
        const response = await fetchAPI<ResponseFormat>("/user/premium/requests", {
            method: "GET",
            requiresAuth: true,
        });
        console.log("getPremiumRequests response", response);
        return response;
    },
    async rejectPremiumRequest(requestId : string) {
        const response = await fetchAPI<ResponseFormat>("/user/premium/reject", {
            method: "POST",
            requiresAuth: true,
            body: {
                request_id : requestId,
            }
        });
        return response;
    },    async acceptPremiumRequest(requestId : string) {
        const response = await fetchAPI<ResponseFormat>("/user/premium/accept", {
            method: "POST",
            requiresAuth: true,
            body: {
                request_id : requestId,
            }
        });
        return response;
    },

    async createPremiumRequest(formData: FormData) {
        const response = await fetchAPI<ResponseFormat>("/user/premium/request", {
            method: "POST",
            requiresAuth: true,
            body: formData
        });
        return response;
    },
};
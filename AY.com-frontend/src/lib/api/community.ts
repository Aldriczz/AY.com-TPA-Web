import type { ResponseFormat } from "../../utils/payload";
import { fetchAPI } from "./api";

export const community = {
    async searchCommunities(query: string, page: number = 1, pageSize: number = 25) {
        const response = await fetchAPI<ResponseFormat>(`/community/search?q=${encodeURIComponent(query)}&page=${page}&pageSize=${pageSize}`, {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },

    async getAllCommunities(page: number, pageSize: number = 25, category?: string, searchQuery?: string) {
        let url = `/community?page=${page}&limit=${pageSize}`;

        if (category) {
            url += `&category_id=${category}`;
        }

        if (searchQuery) {
            url += `&q=${encodeURIComponent(searchQuery)}`;
        }

        const response = await fetchAPI<ResponseFormat>(url, {
            method: "GET",
            requiresAuth: true,
        });

        return response;
    },

    async getAllPendingCommunities() {
        const response = await fetchAPI<ResponseFormat>("/community/pendingCommunity", {
            method: "GET",
            requiresAuth: true,
        });
        console.log(response);

        return response;
    },

    async getUserJoinedCommunities(page: number, pageSize: number = 25, category?: string, searchQuery?: string) {
        let url = `/community/joined?page=${page}&limit=${pageSize}`;
        if (category) {
            url += `&category_id=${category}`;
        }

        if (searchQuery) {
            url += `&q=${encodeURIComponent(searchQuery)}`;
        }

        const response = await fetchAPI<ResponseFormat>(url, {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },

    async getUserPendingRequests(page: number, pageSize: number = 25, category?: string, searchQuery?: string) {
        let url = `/community/pendingUser?page=${page}&limit=${pageSize}`;
        if (category) {
            url += `&category_id=${category}`;
        }

        if (searchQuery) {
            url += `&q=${encodeURIComponent(searchQuery)}`;
        }
        const response = await fetchAPI<ResponseFormat>(url, {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },

    async getCommunityById(communityId: string) {
        const response = await fetchAPI<ResponseFormat>(`/community/${communityId}`, {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },

    async createCommunity(formData: FormData) {
        const response = await fetchAPI<ResponseFormat>("/community", {
            method: "POST",
            body: formData,
            requiresAuth: true,
        });
        return response;
    },

    async createJoinRequest(communityId: string) {
        const response = await fetchAPI<ResponseFormat>(`/community/${communityId}/join`, {
            method: "POST",
            requiresAuth: true,
        });
        return response;
    },

    async leaveCommunity(communityId: string) {
        const response = await fetchAPI<ResponseFormat>(`/community/${communityId}/leave`, {
            method: "POST",
            requiresAuth: true,
        });
        return response;
    },

    async getCommunityMemberCount(communityId: string) {
        const response = await fetchAPI<ResponseFormat>(`/community/${communityId}/members/count`, {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },

    async getAllCommunityMembers(communityId: string) {
        const response = await fetchAPI<ResponseFormat>(`/community/${communityId}/members`, {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },

    async getAllCategories() {
        const response = await fetchAPI<ResponseFormat>("/community/categories", {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },

    async getTopThreeMembers(communityId: string) {
        const response = await fetchAPI<ResponseFormat>(`/community/${communityId}/top-members`, {
            method: "GET",
            requiresAuth: true,
        });
        console.log("Top three members response", response);
        return response;
    },
    async getCommunityMembersByRole(communityId: string, role: string, page: number = 1, limit: number = 25, searchQuery?: string) {
        let url = `/community/${communityId}/members/byRole?role=${role}&page=${page}&limit=${limit}`;

        if (searchQuery) {
            url += `&q=${encodeURIComponent(searchQuery)}`;
        }

        const response = await fetchAPI<ResponseFormat>(url, {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },
    async getCommunityJoinRequests(communityId: string) {
        const response = await fetchAPI<ResponseFormat>(`/community/${communityId}/requests`, {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },
    async approveJoinRequestToCommunity(requestId: string) {
        const response = await fetchAPI<ResponseFormat>(`/community/requests/${requestId}/approve`, {
            method: "POST",
            requiresAuth: true,
        });
        return response;
    },
    async rejectJoinRequestToCommunity(requestId: string) {
        const response = await fetchAPI<ResponseFormat>(`/community/requests/${requestId}/reject`, {
            method: "POST",
            requiresAuth: true,
        });
        return response;
    },
    async promoteToModerator(communityId: string, userId: string) {
        const response = await fetchAPI<ResponseFormat>(`/community/${communityId}/members/promote`, {
            method: "POST",
            requiresAuth: true,
            body: {
              user_id : userId,
            }
        });
        return response;
    },
    async demoteToMember(communityId: string, userId: string) {
        const response = await fetchAPI<ResponseFormat>(`/community/${communityId}/moderators/demote`, {
            method: "POST",
            requiresAuth: true,
            body: {
              user_id : userId,
            }
        });
        return response;
    },
    async approveRequestToCreateCommunity(communityId: string) {
        const response = await fetchAPI<ResponseFormat>(`/community/communityRequests/${communityId}/approve`, {
            method: "POST",
            requiresAuth: true,
        });
        return response;
    },
    async rejectRequestToCreateCommunity(communityId: string) {
        const response = await fetchAPI<ResponseFormat>(`/community/communityRequests/${communityId}/reject`, {
            method: "POST",
            requiresAuth: true,
        });
        return response;
    },
    async updateCategory(categoryId: string, categoryName : string) {
        const response = await fetchAPI<ResponseFormat>(`/community/category/${categoryId}`, {
            method: "PUT",
            requiresAuth: true,
            body: {
                category_id: categoryId,
                category_name: categoryName,
            },
        });
        return response;
    },
    async deleteCategory(categoryId: string) {
        const response = await fetchAPI<ResponseFormat>(`/community/category/${categoryId}`, {
            method: "DELETE",
            requiresAuth: true,
        });
        return response;
    },

    async createCategory(categoryName: string) {
        const response = await fetchAPI<ResponseFormat>("/community/category", {
            method: "POST",
            requiresAuth: true,
            body: {
                category_name: categoryName,
            },
        });
        return response;
    },
};
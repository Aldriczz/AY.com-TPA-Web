import type { ResponseFormat } from "../../utils/payload";
import { fetchAPI } from "./api";

export const search = {
  async getTrendingHashtags() {
    const response = await fetchAPI<ResponseFormat>("/thread/hashtags/trending", {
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

  async searchThreads(query: string, page: number, pageSize: number) {
    const response = await fetchAPI<ResponseFormat>(`/thread/paginated?q=${encodeURIComponent(query)}&page=${page}&pageSize=${pageSize}`, {
      method: "GET",
      requiresAuth: true,
    });
    console.log("Search threads response", response);
    return response;
  },

  async searchUsers(query: string, page: number, pageSize: number) {
    const response = await fetchAPI<ResponseFormat>(`/user/paginated?q=${encodeURIComponent(query)}&page=${page}&pageSize=${pageSize}`, {
      method: "GET",
      requiresAuth: true,
    });
    console.log("Search users response", response);
    return response;
  },

  async searchCommunities(query: string, page: number, pageSize: number) {
    const response = await fetchAPI<ResponseFormat>(`/community/search?q=${encodeURIComponent(query)}&page=${page}&pageSize=${pageSize}`, {
      method: "GET",
      requiresAuth: true,
    });
    return response;
  },

  async searchThreadsByHashtag(hashtag: string, page: number, pageSize: number) {
    const response = await fetchAPI<ResponseFormat>(`/thread/hashtag/${encodeURIComponent(hashtag)}?page=${page}&pageSize=${pageSize}`, {
      method: "GET",
      requiresAuth: true,
    });
    return response;
  }
};

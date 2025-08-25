import type { ResponseFormat } from "../../utils/payload";
import { fetchAPI } from "./api";

export const notification = {
    async getNotificationsByUserId(userId: string) {
        const response = await fetchAPI<ResponseFormat>(`/notification/${userId}`, {
            method: "GET",
            requiresAuth: true,
        });
        return response;
    },
};
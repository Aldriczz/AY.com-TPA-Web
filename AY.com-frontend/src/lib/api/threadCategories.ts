import type { ResponseFormat } from "../../utils/payload";
import { fetchAPI } from "./api";

export const threadCategories = {
    async getAllThreadsCategories(){
        const response = await fetchAPI<ResponseFormat>("/categories", {
            method: "GET",
            requiresAuth: true,
        });
        console.log("CATEGORIES THRWADS: ",response);

        return response;
    },

    async updateCategory(categoryId: string, categoryName: string) {
        const response = await fetchAPI<ResponseFormat>(`/categories/${categoryId}`, {
            method: "PUT",
            requiresAuth: true,
            body: {
                categoryId: categoryId,
                name: categoryName,
            },
        });
        return response;
    },

    async deleteCategory(categoryId: string) {
        const response = await fetchAPI<ResponseFormat>(`/categories/${categoryId}`, {
            method: "DELETE",
            requiresAuth: true,
        });
        return response;
    },

    async createCategory(categoryName: string) {
        const response = await fetchAPI<ResponseFormat>("/categories", {
            method: "POST",
            requiresAuth: true,
            body: {
                name: categoryName,
            },
        });
        return response;
    }
};

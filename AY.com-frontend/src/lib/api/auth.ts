import { navigate } from "svelte-routing";
import { fetchAPI } from "./api";
import type { ResponseFormat } from "../../utils/payload";
import { userAPI } from "./user";
import type { User } from "../interface/interfaces";

import { auth as authAPI } from "./auth";

interface LoginResponse {
  access_token: string;
  user: User;
}
interface AuthResponse extends ResponseFormat {
  data: LoginResponse | User | boolean;
}

interface GoogleAuthResponse {
  tokenId: string;
  accessToken: string;
  profileObj?: {
    email: string;
    name: string;
    imageUrl: string;
  };
}

export const auth = {
  async login(email: string, password: string): Promise<AuthResponse> {
    let user : User;
    try {
      const response = await fetchAPI<AuthResponse>("/auth/login", {
        method: "POST",
        body: { email, password }
      });
      localStorage.setItem("token", (response.data as LoginResponse).access_token);
      const responseUser = await this.getCurrentUser();
      if(responseUser.success){
        user = responseUser.data as User;

        const prefsResponse = await userAPI.getUserPreferences(user.user_id)
          .catch(() => ({ success: false, data: null }));

        if (prefsResponse.success) {
          if (prefsResponse.data.fontSize) {
            localStorage.setItem("ay-font-size", prefsResponse.data.fontSize);
          }
          if (prefsResponse.data.fontColor) {
            localStorage.setItem("ay-font-color", prefsResponse.data.fontColor);
          }
        }
      }
      return response;
    } catch (error) {
      // Not clearAuth(): its page reload would wipe the error before it can be read.
      localStorage.removeItem("token");
      throw error;
    }
  },

  async loginWithGoogle(tokenId: string, accessToken: string): Promise<AuthResponse> {
    try {
      const response = await fetchAPI<AuthResponse>("/auth/google", {
        method: "POST",
        body: { tokenId, accessToken }
      });
      localStorage.setItem("token", (response.data as LoginResponse).access_token);

      const responseUser = await this.getCurrentUser();
      if(responseUser.success){
        const user = responseUser.data as User;

        const prefsResponse = await userAPI.getUserPreferences(user.user_id)
          .catch(() => ({ success: false, data: null }));

        if (prefsResponse.success) {
          if (prefsResponse.data.fontSize) {
            localStorage.setItem("ay-font-size", prefsResponse.data.fontSize);
          }
          if (prefsResponse.data.fontColor) {
            localStorage.setItem("ay-font-color", prefsResponse.data.fontColor);
          }
        }
      }

      return response;
    } catch (error) {
      this.clearAuth();
      throw error;
    }
  },

  async register(
    formData: FormData,
  ): Promise<AuthResponse> {
      return await fetchAPI<AuthResponse>("/auth/register", {
        method: "POST",
        body: formData
      });
  },

  async registerWithGoogle(tokenId: string, accessToken: string, username?: string): Promise<AuthResponse> {
    try {
      let url = "/auth/google/signup";
      if (username) {
        url += `?username=${encodeURIComponent(username)}`;
      }

      const response = await fetchAPI<AuthResponse>(url, {
        method: "POST",
        body: { tokenId, accessToken }
      });
      localStorage.setItem("token", (response.data as LoginResponse).access_token);

      const responseUser = await this.getCurrentUser();
      if(responseUser.success){
        const user = responseUser.data as User;

        const prefsResponse = await userAPI.getUserPreferences(user.user_id)
          .catch(() => ({ success: false, data: null }));

        if (prefsResponse.success) {
          if (prefsResponse.data.fontSize) {
            localStorage.setItem("ay-font-size", prefsResponse.data.fontSize);
          }
          if (prefsResponse.data.fontColor) {
            localStorage.setItem("ay-font-color", prefsResponse.data.fontColor);
          }
        }
      }

      return response;
    } catch (error) {
      this.clearAuth();
      throw error;
    }
  },

  async getCurrentUser(): Promise<ResponseFormat> {
    const token = localStorage.getItem("token");
    if (!token) throw new Error("No token found");

    const response = await fetchAPI<AuthResponse>("/user/getCurrentUser", {
      method: "GET",
      requiresAuth: true
    });
    return response as ResponseFormat;
  },

  logout(): void {
    this.clearAuth();
    navigate("/landing");
  },

  isAuthenticated(): boolean {
    return !!localStorage.getItem("token");
  },

  getToken(): string | null {
    return localStorage.getItem("token");
  },
  async verifyToken(): Promise<boolean> {
    try {
      if (!this.isAuthenticated()) return false;

      const data = await fetchAPI<AuthResponse>("/auth/verifyToken", {
        method: "GET",
        requiresAuth: true
      });
      return !!data.data;
    } catch (err) {
      console.error("Token verification failed:", err);
      this.logout();
      return false;
    }
  },

  async protectRoute(): Promise<boolean> {
    const isAuthenticated = this.isAuthenticated();
    const isValidToken = await this.verifyToken();

    if (!isAuthenticated || !isValidToken) {
      this.logout();
      return false;
    }

    return true;
  },
  clearAuth(): void {
    localStorage.removeItem("token");
    localStorage.removeItem("user");
    localStorage.removeItem("ay-font-size");
    localStorage.removeItem("ay-font-color");
    localStorage.removeItem("ay-theme");
    window.location.reload();
  },

  async getSecurityQuestion(email: string): Promise<ResponseFormat> {
    return await fetchAPI<ResponseFormat>("/auth/forgot-password/get-question", {
      method: "POST",
      body: { email }
    });
  },

  async validateSecurityAnswer(userId: string, answer: string): Promise<ResponseFormat> {
    return await fetchAPI<ResponseFormat>("/auth/forgot-password/validate-answer", {
      method: "POST",
      body: { user_id: userId, answer }
    });
  },

  async resetPassword(userId: string, answer: string, newPassword: string, confirmPassword: string): Promise<ResponseFormat> {
    return await fetchAPI<ResponseFormat>("/auth/forgot-password/reset-password", {
      method: "POST",
      body: { user_id: userId, answer, new_password: newPassword, confirm_password: confirmPassword }
    });
  },

  async sendVerificationCode(email: string): Promise<ResponseFormat> {
    return await fetchAPI<ResponseFormat>("/auth/send-verification-code", {
      method: "POST",
      body: { email }
    });
  },

  async validateVerificationCode(email: string, code: string): Promise<ResponseFormat> {
    return await fetchAPI<ResponseFormat>("/auth/validate-verification-code", {
      method: "POST",
      body: { email, code }
    });
  }
};

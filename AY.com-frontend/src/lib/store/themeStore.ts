import { writable } from "svelte/store";
import { userAPI } from "../api/user";

export type FontSize = "small" | "medium" | "large";
export type FontColor = "default" | "blue" | "yellow" | "green" | "purple";
export type Theme = "light" | "dark";

export const fontColorValues = {
  default: "var(--text-primary)",
  blue: "#1DA1F2",
  yellow: "#FFAD1F",
  green: "#17BF63",
  purple: "#794BC4"
};

export const fontSize = writable<FontSize>("medium");
export const fontColor = writable<FontColor>("default");
export const theme = writable<Theme>("dark");

export const preferencesLoaded = writable<boolean>(false);

export function updateThemeClass(themeName: Theme) {
  if (typeof document !== "undefined") {
    if (themeName === "dark") {
      document.documentElement.classList.add("dark-theme");
      document.documentElement.classList.remove("light-theme");
    } else {
      document.documentElement.classList.add("light-theme");
      document.documentElement.classList.remove("dark-theme");
    }
  }
}

export function toggleTheme() {
  let currentValue: Theme | null = null;

  const unsubscribe = theme.subscribe(value => {
    currentValue = value;
  });
  unsubscribe();

  const newValue: Theme = currentValue === "light" ? "dark" : "light";
  theme.set(newValue);

  localStorage.setItem("ay-theme", newValue);

  updateThemeClass(newValue);
}

export function initializeTheme() {
  if (typeof localStorage !== "undefined") {
    const storedTheme = localStorage.getItem("ay-theme") as Theme;
    if (storedTheme && (storedTheme === "light" || storedTheme === "dark")) {
      theme.set(storedTheme);
      updateThemeClass(storedTheme);
    } else {
      theme.set("dark");
      updateThemeClass("dark");
      localStorage.setItem("ay-theme", "dark");
    }
  }
}

export function setFontSize(size: FontSize) {
  fontSize.set(size);
  localStorage.setItem("ay-font-size", size);
}

export function setFontColor(color: FontColor) {
  fontColor.set(color);
  localStorage.setItem("ay-font-color", color);
}

export function initializeFontSettings() {
  let isLoaded = false;
  const unsubscribe = preferencesLoaded.subscribe(value => { isLoaded = value; });
  unsubscribe();

  if (isLoaded) return;

  if (typeof localStorage !== "undefined") {
    const storedSize = localStorage.getItem("ay-font-size") as FontSize;
    const storedColor = localStorage.getItem("ay-font-color") as FontColor;

    if (storedSize && (storedSize === "small" || storedSize === "medium" || storedSize === "large")) {
      setFontSize(storedSize);
    } else {
      setFontSize("medium");
    }

    if (storedColor && (storedColor === "default" || storedColor === "blue" ||
        storedColor === "yellow" || storedColor === "green" || storedColor === "purple")) {
      setFontColor(storedColor);
    } else {
      setFontColor("default");
    }
  }

  preferencesLoaded.set(true);
}
export async function fetchUserPreferences(userId: string): Promise<boolean> {
  let isLoaded = false;
  const unsubscribe = preferencesLoaded.subscribe(value => { isLoaded = value; });
  unsubscribe();

  if (isLoaded) return true;

  try {
    const response = await userAPI.getUserPreferences(userId);
    console.log("User preferences response", response);
    if (response && response.success) {
      if (response.data.font_size) {
        setFontSize(response.data.font_size as FontSize);
      }

      if (response.data.font_color) {
        setFontColor(response.data.font_color as FontColor);
      }

      preferencesLoaded.set(true);
      return true;
    }

    initializeFontSettings();
    return true;
  } catch (error) {
      const errorMsg = String(error);
      console.error("Error fetching user preferences:", errorMsg);
    }
    initializeFontSettings();
    return false;
  }

export async function savePreferences(userId: string): Promise<boolean> {
  let currentSize: FontSize = "medium";
  let currentColor: FontColor = "default";

  const unsubSize = fontSize.subscribe(value => { currentSize = value; });
  unsubSize();

  const unsubColor = fontColor.subscribe(value => { currentColor = value; });
  unsubColor();  try {
    const response = await userAPI.updateUserPreferences(userId, {
      font_size: currentSize,
      font_color: currentColor
    });

    return response.success;
  } catch {
    return false;
  }
}
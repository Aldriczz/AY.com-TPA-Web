import type { User } from "../interface/interfaces";
import * as themeStore from "./themeStore";

export type FontSize = themeStore.FontSize;
export type FontColor = themeStore.FontColor;
export const fontSize = themeStore.fontSize;
export const fontColor = themeStore.fontColor;

export function setFontSize(size: FontSize): void {
  themeStore.setFontSize(size);
}

export function setFontColor(color: FontColor): void {
  themeStore.setFontColor(color);
}

export async function initializeFontSettings(user: User): Promise<void> {
  await themeStore.fetchUserPreferences(user.user_id);
}

export async function savePreferences(userId: string): Promise<boolean> {
  return themeStore.savePreferences(userId);
}
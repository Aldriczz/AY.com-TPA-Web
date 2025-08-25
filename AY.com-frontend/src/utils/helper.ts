import { formatDistanceToNow, format, isYesterday, isToday, differenceInDays } from "date-fns";
import type { Thread, Time, Notification } from "../lib/interface/interfaces";

export function formatTimestamp(createdAt: Time | Date | null | undefined): string {
    if (!createdAt) return "";

    try {
        let date: Date;

        if (createdAt instanceof Date) {
            date = createdAt;
        } else if (typeof createdAt === "object" && "seconds" in createdAt && createdAt.seconds) {
            date = new Date(createdAt.seconds * 1000);
        } else if (typeof createdAt === "number") {
            date = new Date(createdAt);
        } else if (typeof createdAt === "string") {
            date = new Date(createdAt);
        } else {
            return "";
        }

        if (isNaN(date.getTime())) {
            return "";
        }

        return formatDistanceToNow(date, { addSuffix: true });
    } catch (error) {
        console.error("Error formatting timestamp:", error);
        return "";
    }
}

export function formatExactTimestamp(createdAt: Time | Date | null | undefined): string {
    if (!createdAt) return "";

    try {
        let date: Date;

        if (createdAt instanceof Date) {
            date = createdAt;
        } else if (typeof createdAt === "object" && "seconds" in createdAt && createdAt.seconds) {
            date = new Date(createdAt.seconds * 1000);
        } else if (typeof createdAt === "number") {
            date = new Date(createdAt);
        } else if (typeof createdAt === "string") {
            date = new Date(createdAt);
        } else {
            return "";
        }

        if (isNaN(date.getTime())) {
            return "";
        }

        return format(date, "MMM d, yyyy 'at' h:mm a");
    } catch (error) {
        console.error("Error formatting timestamp:", error);
        return "";
    }
}

export function sortAndFormatDateThread(threads: Thread[]) {
    threads = threads.map((thread) => ({
        ...thread,
        formatted_created_at: thread.created_at?.seconds
            ? new Date(thread.created_at.seconds * 1000)
            : null,
    }));
    threads.sort((a, b) => {
        const timeA = a.formatted_created_at?.getTime() || 0;
        const timeB = b.formatted_created_at?.getTime() || 0;
        return timeB - timeA;
    });
    return threads;
}

export function sortAndFormatDateNotifications(notifications: Notification[]) {
    notifications = notifications.map((notification) => ({
        ...notification,
        formatted_created_at: notification.created_at?.seconds
            ? new Date(notification.created_at.seconds * 1000)
            : null,
    }));
    notifications.sort((a, b) => {
        const timeA = a.formatted_created_at?.getTime() || 0;
        const timeB = b.formatted_created_at?.getTime() || 0;
        return timeB - timeA;
    });
    return notifications;
}

export function formatChatTimestamp(createdAt: Time | Date | null | undefined): string {
    if (!createdAt) return "";

    try {
        let date: Date;

        if (createdAt instanceof Date) {
            date = createdAt;
        } else if (typeof createdAt === "object" && "seconds" in createdAt && createdAt.seconds) {
            date = new Date(createdAt.seconds * 1000);
        } else if (typeof createdAt === "number") {
            date = new Date(createdAt);
        } else if (typeof createdAt === "string") {
            date = new Date(createdAt);
        } else {
            return "";
        }

        if (isNaN(date.getTime())) {
            return "";
        }

        const timeFormat = "HH:mm";
        const now = new Date();

        const timeString = format(date, timeFormat);

        if (isToday(date)) {
            return `Today, ${timeString}`;
        }

        if (isYesterday(date)) {
            return `Yesterday, ${timeString}`;
        }

        const daysDiff = differenceInDays(now, date);
        if (daysDiff < 7) {
            return `${format(date, "EEEE")}, ${timeString}`;
        }

        if (date.getFullYear() === now.getFullYear()) {
            return `${format(date, "MMM d")}, ${timeString}`;
        }

        return `${format(date, "MMM d, yyyy")}, ${timeString}`;
    } catch (error) {
        console.error("Error formatting chat timestamp:", error);
        return "";
    }
}
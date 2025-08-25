<script lang="ts">
    import { onMount } from "svelte";
    import { notification } from "../../lib/api/notification";
    import type { Notification, User } from "../../lib/interface/interfaces";
    import { theme } from "../../lib/store/themeStore";
    import NotificationSkeleton from "./NotificationSkeleton.svelte";
    import { formatTimestamp } from "../../utils/helper";
    import { navigate } from "svelte-routing";

    export let user: User;
    let notifications: Notification[] = [];
    let loading: boolean = true;
    let activeTab: "all" | "verified" | "mentions" = "all";
    let filteredNotifications: Notification[] = [];


    function getNotificationIcon(type: string): string {
        switch (type) {
            case "like_thread":
                return "❤️";
            case "retweet_thread":
                return "🔄";
            case "follow":
                return "👤";
            case "thread_reply":
                return "💬";
            default:
                return "🔔";
        }
    }

    function filterNotifications() {
        if (activeTab === "all") {
            filteredNotifications = notifications;
        } else if (activeTab === "verified") {
            filteredNotifications = notifications.filter(n => n.sender?.is_verified);
        } else if (activeTab === "mentions") {
            filteredNotifications = notifications.filter(n =>
                n.notification_type === "thread_reply" ||
                n.message.includes("@" + user.username)
            );
        }
    }

    function setActiveTab(tab: "all" | "verified" | "mentions") {
        activeTab = tab;
        filterNotifications();
    }

    onMount(async () => {
        try {
            const response = await notification.getNotificationsByUserId(user.user_id);
            if (response.success) {
                notifications = response.data.Notifications;
                filterNotifications();
                console.log("response", notifications);
            } else {
                console.error("Error fetching notifications:", response.message);
            }
        } catch (error) {
            console.error("Failed to fetch notifications:", error);
        } finally {
            loading = false;
        }
    });
</script>

<div class="notification-container {$theme}">
    <div class="notification-header">
        <div class="header-title">
            <h2>Notifications</h2>
            <div class="header-settings">
                <button type="button" class="settings-button" aria-label="Settings">
                    <svg viewBox="0 0 24 24" width="20" height="20">
                        <path fill="currentColor" d="M10.54 1.75h2.92l1.57 2.36c.11.17.32.25.53.21l2.53-.59 2.17 2.17-.58 2.54c-.05.2.04.41.21.53l2.36 1.57v2.92l-2.36 1.57c-.17.12-.26.33-.21.53l.58 2.54-2.17 2.17-2.53-.59c-.21-.04-.42.04-.53.21l-1.57 2.36h-2.92l-1.58-2.36c-.11-.17-.32-.25-.52-.21l-2.54.59-2.17-2.17.58-2.54c.05-.2-.03-.41-.21-.53l-2.35-1.57v-2.92L4.1 8.97c.18-.12.26-.33.21-.53L3.73 5.9 5.9 3.73l2.54.59c.2.04.41-.04.52-.21l1.58-2.36zm1.07 2l-.98 1.47C10.05 6.08 9 6.5 7.99 6.27l-1.46-.34-.6.6.33 1.46c.24 1.01-.18 2.07-1.05 2.64l-1.46.98v.78l1.46.98c.87.57 1.29 1.63 1.05 2.64l-.33 1.46.6.6 1.46-.34c1.01-.23 2.06.19 2.64 1.05l.98 1.47h.78l.97-1.47c.58-.86 1.63-1.28 2.65-1.05l1.45.34.61-.6-.34-1.46c-.23-1.01.18-2.07 1.05-2.64l1.47-.98v-.78l-1.47-.98c-.87-.57-1.28-1.63-1.05-2.64l.34-1.46-.61-.6-1.45.34c-1.02.23-2.07-.19-2.65-1.05l-.97-1.47h-.78zM12 10.5c-.83 0-1.5.67-1.5 1.5s.67 1.5 1.5 1.5c.82 0 1.5-.67 1.5-1.5s-.68-1.5-1.5-1.5zM8.5 12c0-1.93 1.56-3.5 3.5-3.5 1.93 0 3.5 1.57 3.5 3.5s-1.57 3.5-3.5 3.5c-1.94 0-3.5-1.57-3.5-3.5z"></path>
                    </svg>
                </button>
            </div>
        </div>
        <div class="notification-tabs">
            <button
                type="button"
                class="tab-button {activeTab === "all" ? "active" : ""}"
                on:click={() => setActiveTab("all")}
            >
                All
            </button>
            <button
                type="button"
                class="tab-button {activeTab === "verified" ? "active" : ""}"
                on:click={() => setActiveTab("verified")}
            >
                Verified
            </button>
            <button
                type="button"
                class="tab-button {activeTab === "mentions" ? "active" : ""}"
                on:click={() => setActiveTab("mentions")}
            >
                Mentions
            </button>
        </div>
    </div>

    {#if loading}
        <NotificationSkeleton count={5} />
    {:else if !filteredNotifications}
        <div class="empty-notifications">
            <div class="empty-icon">🔔</div>
            <h3>No notifications yet</h3>
            <p>When someone interacts with you or your threads, you'll see it here.</p>
        </div>
    {:else}
        {#each filteredNotifications as notif (notif.notification_id)}
            <div class="notification-item" on:click={() => {navigate(`threadReplies/${notif.resource_id}`);}}>
                <div class="notification-content">
                    <div class="notification-icon">
                        {getNotificationIcon(notif.notification_type)}
                    </div>
                    <div class="notification-avatar">
                        {#if notif.sender && notif.sender.profile_picture_url}
                            <img src={notif.sender.profile_picture_url} alt={notif.sender?.username || "User"} />
                        {:else}
                            <div class="default-avatar">{notif.sender?.username?.[0]?.toUpperCase() || "?"}</div>
                        {/if}
                    </div>
                    <div class="notification-details">
                        <div class="notification-user">
                            <span class="username">{notif.sender?.name || "Unknown User"}</span>
                            {#if notif.sender?.is_verified}
                                <span class="verified-badge">✓</span>
                            {/if}
                        </div>
                        <span class="user-handle">@{notif.sender?.username || "unknown"}</span>
                        <div class="notification-message">{notif.message}</div>
                        <div class="notification-time">{formatTimestamp(notif.created_at)}</div>
                    </div>
                    <div class="notification-actions">
                        <button class="action-button" type="button" on:keydown={(e) => e.key === "Enter" && navigate(`threadReplies/${notif.resource_id}`)}>
                            <span class="dots">•••</span>
                        </button>
                    </div>
                </div>
            </div>
        {/each}
    {/if}
</div>

<style>
    .notification-container {
        width: 100%;
        /* max-width: 600px; */
        margin: 0;
        border: 1px solid var(--border-color);
        border-top: none;
        background-color: var(--bg-primary);
        border-radius: 0;
        overflow: hidden;
        transition: background-color 0.3s ease, color 0.3s ease, border-color 0.3s ease;
    }

    .notification-container.dark {
        --bg-primary: #000000;
        --bg-secondary: #16181c;
        --text-primary: #E7E9EA;
        --text-secondary: #71767b;
        --border-color: #2F3336;
        --accent-color: #1D9BF0;
        --hover-bg: rgba(239, 243, 244, 0.1);
        --loading-bg: #333639;
        --loading-highlight: #1D9BF0;
        --tab-indicator: #1D9BF0;
        --settings-button: #71767b;
        --dots-color: #71767b;
        --notification-icon-bg: rgba(29, 155, 240, 0.1);
        --heart-color: #F91880;
    }

    .notification-container.light {
        --bg-primary: #FFFFFF;
        --bg-secondary: #F7F9FA;
        --text-primary: #0F1419;
        --text-secondary: #536471;
        --border-color: #EFF3F4;
        --accent-color: #1D9BF0;
        --hover-bg: rgba(15, 20, 25, 0.1);
        --loading-bg: #f3f3f3;
        --loading-highlight: #1D9BF0;
        --tab-indicator: #1D9BF0;
        --settings-button: #536471;
        --dots-color: #536471;
        --notification-icon-bg: rgba(29, 155, 240, 0.1);
        --heart-color: #F91880;
    }

    .notification-header {
        padding: 10px 15px 0;
        position: sticky;
        top: 0;
        background-color: var(--bg-primary);
        backdrop-filter: blur(5px);
        z-index: 1;
        transition: background-color 0.3s ease;
    }

    .header-title {
        display: flex;
        justify-content: space-between;
        align-items: center;
        margin-bottom: 10px;
    }

    .notification-header h2 {
        margin: 0;
        font-size: 20px;
        font-weight: bold;
        color: var(--text-primary);
    }

    .header-settings {
        display: flex;
    }

    .settings-button {
        background: transparent;
        border: none;
        color: var(--settings-button);
        width: 36px;
        height: 36px;
        border-radius: 50%;
        display: flex;
        align-items: center;
        justify-content: center;
        cursor: pointer;
        transition: background-color 0.2s;
    }

    .settings-button:hover {
        background-color: var(--hover-bg);
    }

    .notification-tabs {
        display: flex;
        border-bottom: 1px solid var(--border-color);
    }

    .tab-button {
        flex: 1;
        padding: 15px 0;
        background: transparent;
        border: none;
        color: var(--text-secondary);
        font-weight: bold;
        position: relative;
        cursor: pointer;
        transition: color 0.2s;
    }

    .tab-button:hover {
        background-color: var(--hover-bg);
    }

    .tab-button.active {
        color: var(--text-primary);
    }

    .tab-button.active::after {
        content: '';
        position: absolute;
        bottom: 0;
        left: 50%;
        transform: translateX(-50%);
        width: 60px;
        height: 4px;
        background-color: var(--tab-indicator);
        border-radius: 4px 4px 0 0;
    }

    .notification-item {
        padding: 15px;
        border-bottom: 1px solid var(--border-color);
        transition: background-color 0.2s;
        color: var(--text-primary);
    }

    .notification-item:hover {
        background-color: var(--hover-bg);
        cursor: pointer;
    }

    .unread {
        background-color: var(--bg-secondary);
    }

    .notification-content {
        position: relative;
        display: flex;
    }

    .notification-icon {
        width: 20px;
        font-size: 16px;
        display: flex;
        align-items: flex-start;
        justify-content: center;
        padding-top: 10px;
        margin-right: 10px;
    }

    .notification-avatar {
        width: 40px;
        height: 40px;
        border-radius: 50%;
        overflow: hidden;
        margin-right: 10px;
        flex-shrink: 0;
    }

    .notification-avatar img {
        width: 100%;
        height: 100%;
        object-fit: cover;
    }

    .default-avatar {
        width: 100%;
        height: 100%;
        display: flex;
        align-items: center;
        justify-content: center;
        background-color: var(--accent-color);
        color: white;
        font-weight: bold;
        font-size: 16px;
    }

    .notification-details {
        flex: 1;
        min-width: 0;
        padding-right: 30px;
    }

    .notification-user {
        display: flex;
        align-items: center;
        margin-bottom: 2px;
    }

    .username {
        font-weight: bold;
        margin-right: 5px;
        color: var(--text-primary);
        white-space: nowrap;
        overflow: hidden;
        text-overflow: ellipsis;
    }

    .verified-badge {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        background-color: var(--accent-color);
        color: white;
        border-radius: 50%;
        width: 16px;
        height: 16px;
        font-size: 10px;
        line-height: 1;
        margin: 0 5px;
        flex-shrink: 0;
    }

    .user-handle {
        color: var(--text-secondary);
        font-size: 14px;
        white-space: nowrap;
        overflow: hidden;
        text-overflow: ellipsis;
        display: block;
        margin-bottom: 4px;
    }

    .notification-message {
        margin-bottom: 5px;
        line-height: 1.4;
        word-break: break-word;
    }

    .notification-time {
        color: var(--text-secondary);
        font-size: 13px;
    }

    .notification-actions {
        position: absolute;
        top: 0;
        right: 0;
    }

    .action-button {
        background: transparent;
        border: none;
        padding: 5px;
        color: var(--dots-color);
        cursor: pointer;
        border-radius: 50%;
        width: 30px;
        height: 30px;
        display: flex;
        align-items: center;
        justify-content: center;
    }

    .action-button:hover {
        background-color: var(--hover-bg);
    }

    .dots {
        font-size: 14px;
        letter-spacing: 1px;
        transform: rotate(90deg);
    }

    .loading-container {
        padding: 30px;
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        color: var(--text-secondary);
    }

    .loading-spinner {
        width: 30px;
        height: 30px;
        border: 3px solid var(--loading-bg);
        border-top: 3px solid var(--loading-highlight);
        border-radius: 50%;
        animation: spin 1s linear infinite;
        margin-bottom: 15px;
    }

    @keyframes spin {
        0% { transform: rotate(0deg); }
        100% { transform: rotate(360deg); }
    }

    .empty-notifications {
        padding: 40px 20px;
        text-align: center;
        color: var(--text-secondary);
    }

    .empty-icon {
        font-size: 40px;
        margin-bottom: 10px;
    }

    .empty-notifications h3 {
        margin: 10px 0;
        font-size: 18px;
        font-weight: bold;
        color: var(--text-primary);
    }

    .empty-notifications p {
        margin: 0;
        font-size: 15px;
        line-height: 1.5;
    }

    .notification-icon:has(:-webkit-any(:not(svg))) {
        color: var(--heart-color);
    }

    @media (max-width: 768px) {
        .notification-container {
            border-left: none;
            border-right: none;
            max-width: 100%;
        }
    }

    @media (max-width: 480px) {
        .notification-item {
            padding: 12px 10px;
        }

        .notification-icon {
            width: 18px;
            font-size: 14px;
            margin-right: 8px;
        }

        .notification-avatar {
            width: 35px;
            height: 35px;
        }

        .username, .user-handle {
            font-size: 0.9rem;
        }

        .notification-message {
            font-size: 0.95rem;
        }

        .notification-time {
            font-size: 0.8rem;
        }

        .tab-button.active::after {
            width: 40px;
        }
    }
</style>
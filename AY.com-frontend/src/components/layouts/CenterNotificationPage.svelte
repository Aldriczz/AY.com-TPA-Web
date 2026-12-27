<script lang="ts">
    import { onMount } from "svelte";
    import { notification } from "../../lib/api/notification";
    import type { Notification, User } from "../../lib/interface/interfaces";

    import NotificationSkeleton from "./NotificationSkeleton.svelte";
    import { formatTimestamp } from "../../utils/helper";
    import { link } from "svelte-routing";
    import Avatar from "../Avatar.svelte";
    import Icon, { type IconName } from "../Icon.svelte";
    import StateMessage from "../StateMessage.svelte";
    import VerifiedBadge from "../VerifiedBadge.svelte";

    export let user: User;
    let notifications: Notification[] = [];
    let loading: boolean = true;
    let failed = false;
    let activeTab: "all" | "verified" | "mentions" = "all";
    let filteredNotifications: Notification[] = [];

    function getNotificationIcon(type: string): IconName {
        switch (type) {
            case "like_thread":
                return "heart";
            case "retweet_thread":
                return "repost";
            case "follow_user":
                return "person";
            case "reply_thread":
            case "mention_user":
                return "message";
            default:
                return "bell";
        }
    }

    function filterNotifications() {
        if (activeTab === "all") {
            filteredNotifications = notifications;
        } else if (activeTab === "verified") {
            filteredNotifications = notifications.filter(n => n.sender?.is_verified);
        } else if (activeTab === "mentions") {
            filteredNotifications = notifications.filter(n =>
                n.notification_type === "reply_thread" ||
                n.notification_type === "mention_user" ||
                n.message.includes("@" + user.username)
            );
        }
    }

    function setActiveTab(tab: "all" | "verified" | "mentions") {
        activeTab = tab;
        filterNotifications();
    }

    async function load() {
        loading = true;
        failed = false;
        try {
            const response = await notification.getNotificationsByUserId(user.user_id);
            if (response.success) {
                notifications = response.data.Notifications || [];
                filterNotifications();
            } else {
                failed = true;
                console.error("Error fetching notifications:", response.message);
            }
        } catch (error) {
            failed = true;
            console.error("Failed to fetch notifications:", error);
        } finally {
            loading = false;
        }
    }

    onMount(load);
</script>

<main>
  <div class="page-head">
    <div class="page-title">
      <h1>Notifications</h1>
    </div>
    <div class="tabs">
      <button type="button" class="tab" class:active={activeTab === "all"} aria-pressed={activeTab === "all"} on:click={() => setActiveTab("all")}>All</button>
      <button type="button" class="tab" class:active={activeTab === "verified"} aria-pressed={activeTab === "verified"} on:click={() => setActiveTab("verified")}>From verified</button>
      <button type="button" class="tab" class:active={activeTab === "mentions"} aria-pressed={activeTab === "mentions"} on:click={() => setActiveTab("mentions")}>Replies and mentions</button>
    </div>
  </div>

  {#if loading}
    <NotificationSkeleton count={5} />
  {:else if failed}
    <StateMessage error title="Notifications could not be loaded" text="The server did not answer as expected." action="Try again" on:action={load} />
  {:else if filteredNotifications.length === 0}
    <StateMessage title={activeTab === "all" ? "No notifications yet" : "None of this kind yet"} text="When somebody follows you or reacts to a post of yours, you see it here." />
  {:else}
    <ul class="sheet rows">
      {#each filteredNotifications as notif (notif.notification_id)}
        <li>
          <a class="notice" href={notif.notification_type === "follow_user" && notif.sender ? `/profile/${notif.sender.user_id}` : `/threadReplies/${notif.resource_id}`} use:link>
            <span class="kind"><Icon name={getNotificationIcon(notif.notification_type)} size={20} /></span>
            <Avatar src={notif.sender?.profile_picture_url} name={notif.sender?.name || "?"} />
            <span class="text">
              <span class="person-name">{notif.sender?.name || "Unknown User"}{#if notif.sender?.is_verified}<VerifiedBadge size="small" />{/if}</span>
              <span class="message">{notif.message}</span>
            </span>
            <span class="time">{formatTimestamp(notif.created_at)}</span>
          </a>
        </li>
      {/each}
    </ul>
  {/if}
</main>

<style>
  .rows li {
    padding: 0;
  }

  .notice {
    display: flex;
    flex: 1;
    align-items: flex-start;
    gap: var(--s3);
    min-width: 0;
    padding: var(--s4) 20px;
    color: inherit;
    text-decoration: none;
  }

  .notice:hover {
    background: var(--hover-bg);
    color: inherit;
  }

  .notice:active {
    background: var(--border-color);
  }

  .notice:focus-visible {
    outline-offset: -3px;
  }

  .kind {
    flex: none;
    padding-top: 11px;
    color: var(--text-secondary);
  }

  .text {
    flex: 1;
    min-width: 0;
  }

  .message {
    display: block;
    color: var(--text-secondary);
    font-size: 0.9375rem;
    overflow-wrap: anywhere;
  }

  .time {
    flex: none;
    color: var(--text-secondary);
    font-size: var(--t-sm);
  }

  @media (max-width: 700px) {
    .notice {
      padding: var(--s3);
    }

    .kind {
      display: none;
    }
  }
</style>

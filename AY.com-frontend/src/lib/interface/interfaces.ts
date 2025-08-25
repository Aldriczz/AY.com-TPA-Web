export interface Thread {
    thread_id: string;
    user: User;
    content: string;
    reply_permission : string;
    is_pinned : boolean;
    parent_thread_id: string | null;
    community_id: string | null;
    created_at?: Time | null;
    updated_at?: Time | null;
    formatted_created_at?: Date | null;
    media?: ThreadMedia[];
    likes_count: number | 0;
    retweets_count: number | 0;
    replies_count: number | 0;
    views_count: number | 0;
    is_liked?: boolean;
    is_retweeted?: boolean;
    is_reposted?: boolean;
    is_bookmark?: boolean;
    categories: CategoryThread[] | null;
    category_id?: string | null;
    is_advertisement?: boolean;
}

export interface ThreadMedia {
  media_id: string;
  thread_id: string;
  media_url: string;
  media_type: string;
  created_at?: Time | null;
}

export interface ThreadsResponse {
  threads: Thread[];
  total_count: number;
  has_more: boolean;
}

export interface ThreadsResponseData {
  success: boolean;
  message: string;
  data: ThreadsResponse;
}

export interface User{
    user_id: string;
    name: string;
    username: string;
    email: string;
    gender: string;
    profile_picture_url: string;
    banner_url: string;
    date_of_birth: string;
    bio?: string;
    is_deactivated: boolean;
    is_admin: boolean | false;
    is_verified: boolean;
    follower_count?: number;
    following_count?: number;
    created_at?: Time | null;
    formatted_created_at?: Date | null;
    is_follow?: boolean;
    is_banned?: boolean;
    is_reported?: boolean;
    is_blocked?: boolean;
}

export interface Notification {
  notification_id: string;
  notification_type: string;
  recipient_id: string;
  resource_id: string;
  resource_type: string;
  message: string;
  created_at?: Time | null;
  formatted_created_at?: Date | null;
  sender: User | null;
}

export interface Time{
    seconds: number;
    nanoseconds?: number;
}

export interface Category {
    category_id: string;
    category_name: string;
    created_at?: Time | null;
    updated_at?: Time | null;
}

export interface CategoryThread {
    category_id: string;
    name: string;
    created_at?: Time | null;
    updated_at?: Time | null;
}

export interface Conversation {
  conversation_id: string;
  is_group: boolean;
  created_at?: Time | null;
  updated_at?: Time | null;
  participants: User[];
  last_message?: Message;
}

export interface UserMessage {
  user_id: string;
  name: string;
  username: string;
  profile_picture_url: string;
  is_verified: boolean;
}

export interface MessageMedia {
  media_id: string;
  message_id: string;
  media_url: string;
  media_type: string;
  created_at?: Time | null;
}

export interface Message {
  message_id: string;
  conversation_id: string;
  sender_id: string;
  sender?: UserMessage;
  content: string;
  is_unsent: boolean;
  created_at?: Time | null;
  updated_at?: Time | null;
  media: MessageMedia[];
}

export interface MessagesResponse {
  messages: Message[];
  total_count: number;
  has_more: boolean;
}

export interface Community {
    community_id: string;
    name: string;
    description: string;
    logo_url: string;
    banner_url?: string;
    creator_id: string;
    status: string;
    category_id?: string;
    Category?: Category;
    rule_description?: string;
    created_at: Time | null;
    updated_at: Time | null;
    member_count?: number;
    is_joined?: boolean;
    is_requested?: boolean;
    is_moderator?: boolean;
    is_owner?: boolean;
}

export interface CommunityMember {
    member_id: string;
    community_id: string;
    user_id: string;
    role: string;
    created_at: string;
    updated_at: string;
    name: string;
    username: string;
    profile_picture_url?: string;
    is_verified?: boolean;
};

export interface JoinRequest {
    request_id: string;
    community_id: string;
    user_id: string;
    status: string;
    created_at: Time | null;
    updated_at: Time | null;
    name: string;
    username: string;
    profile_picture_url?: string;
    is_verified?: boolean;
};
export interface BlockedUser {
    blocked_user_id: string;
    blocker_user_id: string;
    blocked_user_details: User;
};

export interface PremiumRequest {
  request_id: string;
  face_picture_url: string;
  reason: string;
  status: string;
  created_at: Time | null;
  user_details: User;
}

export interface ReportRequest {
  report_id: string;
  reporter_user_id: string;
  reported_user_id: string;
  reason: string;
  created_at: Time | null;
  reported_user_details: User;
}
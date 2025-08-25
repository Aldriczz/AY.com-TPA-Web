import type { Category, Time } from "./interfaces";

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
    requested_to_join?: boolean;
    is_member?: boolean;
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
}

import '@inertiajs/core';

export interface User {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    created_at: string;
    updated_at: string;
    deleted_at: string | null;
    two_factor_confirmed_at: string | null;
    roles?: Role[];
}

export interface Permission {
    id: number;
    name: string;
    created_at: string;
    updated_at: string;
}

export interface PermissionGroup {
    module: string;
    permissions: Permission[];
}

export interface Role {
    id: number;
    name: string;
    created_at: string;
    updated_at: string;
    permissions?: Permission[];
}

export type SettingType = 'text' | 'boolean' | 'number' | 'json';

export interface Setting {
    id: number;
    key: string;
    value: string | null;
    type: SettingType;
    public: boolean;
    created_at: string;
    updated_at: string;
    deleted_at: string | null;
}

export interface Activity {
    id: number;
    description: string;
    subject_type: string | null;
    subject_id: string | null;
    event: string | null;
    causer_id: number | null;
    properties: {
        attributes?: Record<string, unknown>;
        old?: Record<string, unknown>;
        email?: string;
        ip?: string;
    } | null;
    created_at: string;
    causer?: User;
}

export interface AppNotification {
    id: number;
    type: string;
    title: string;
    body: string | null;
    url: string | null;
    read_at: string | null;
    created_at: string;
}

export interface ApiToken {
    id: number;
    name: string;
    abilities: string[];
    last_used_at: string | null;
    created_at: string;
}

/** A module's sidebar link, from modules.Nav. */
export interface NavLink {
    title: string;
    href: string;
    icon: string;
    group: 'main' | 'admin';
}

/** The envelope repositories.Page sends for every list. */
export interface Paginated<T> {
    items: (T & { order_no: number })[];
    prev_page: number | null;
    current_page: number;
    next_page: number | null;
    total_page: number;
    per_page: number;
}

/** spatie/laravel-query-builder's URL shape, which repositories.ListQuery reads. */
export interface ListQuery {
    filter: Record<string, string> | null;
    sort: string;
    page: number;
    per_page: number;
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: {
            name: string;
            status: string | null;
            auth: { user: User | null; permissions: string[]; avatar: string };
            navigation: NavLink[];
            notifications: { unread: number; recent: AppNotification[] };
            /** Every feature flag's value, from features.All. */
            flags: Record<string, boolean | string>;
            /** The public settings, decoded by type. */
            settings: Record<string, unknown>;
            features: {
                twoFactor: boolean;
                registration: 'open' | 'invite' | 'closed';
                /** The social login providers whose client ID and secret are set. */
                social: string[];
            };
        };
        flashDataType: {
            status?: string;
            /** A new API token's secret, flashed once when it's created. */
            token?: string;
        };
    }
}

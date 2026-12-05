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

export interface Setting {
    id: number;
    key: string;
    value: string | null;
    created_at: string;
    updated_at: string;
    deleted_at: string | null;
}

export interface Activity {
    id: number;
    description: string;
    subject_type: string | null;
    subject_id: number | null;
    event: string | null;
    causer_id: number | null;
    properties: {
        attributes?: Record<string, unknown>;
        old?: Record<string, unknown>;
    } | null;
    created_at: string;
    causer?: User;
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
            features: { twoFactor: boolean };
        };
        flashDataType: {
            status?: string;
        };
    }
}

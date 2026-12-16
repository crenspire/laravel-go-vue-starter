import type { User } from '@/types/auth';

export type Paginated<T> = {
    data: T[];
    current_page: number;
    last_page: number;
    per_page: number;
    total: number;
    from: number | null;
    to: number | null;
};

export type AdminUser = User & { roles: string[] };

export type Role = {
    id: number;
    name: string;
    permissions: string[];
    users_count: number;
};

export type PermissionRow = {
    id: number;
    name: string;
    roles: string[];
};

export type Activity = {
    id: number;
    log_name: string;
    description: string;
    event: string | null;
    subject_type: string | null;
    subject_id: string | null;
    causer: { id: number; name: string } | null;
    properties: Record<string, unknown>;
    created_at: string;
};

export type ApiToken = {
    id: number;
    name: string;
    abilities: string[];
    last_used_at: string | null;
    expires_at: string | null;
    created_at: string;
};

export type Backup = {
    disk: string;
    path: string;
    size: number;
    created_at: string;
};

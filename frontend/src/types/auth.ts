export type UserRole = 'admin' | 'user';

export type User = {
    id: number;
    name: string;
    username?: string | null;
    email: string;
    phone_number?: string | null;
    role: UserRole;
    avatar?: string | null;
    nisn?: string | null;
    school_name?: string | null;
    school_type?: string | null;
    grade?: string | null;
    graduation_year?: number | null;
    province?: string | null;
    city?: string | null;
    target_ptn?: string | null;
    target_major?: string | null;
    target_jenjang?: string | null;
    target_ptn_2?: string | null;
    target_major_2?: string | null;
    target_jenjang_2?: string | null;
    target_ptn_3?: string | null;
    target_major_3?: string | null;
    target_jenjang_3?: string | null;
    target_ptn_4?: string | null;
    target_major_4?: string | null;
    target_jenjang_4?: string | null;
    bio?: string | null;
    email_verified_at: string | null;
    created_at: string;
    updated_at: string;
    [key: string]: unknown;
};

export type Auth = {
    user: User;
};

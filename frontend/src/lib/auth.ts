import 'server-only';
import { cookies } from 'next/headers';
import { unwrap } from '@/lib/api/jsend';
import { demoRole, demoUser, isDemo } from '@/lib/demo';
import type { User } from '@/types';

const apiUrl = process.env.API_URL ?? 'http://localhost:8080';

export interface AuthState {
    user: User | null;
    passwordRules: string;
}

const guest: AuthState = { user: null, passwordRules: 'minlength: 8;' };

export async function getAuth(): Promise<AuthState> {
    if (isDemo) {
        const role = await demoRole();

        return { ...guest, user: role ? demoUser(role) : null };
    }

    try {
        const response = await fetch(`${apiUrl}/api/auth/me`, {
            headers: { Accept: 'application/json', Cookie: (await cookies()).toString() },
            cache: 'no-store',
        });
        if (!response.ok) {
            return guest;
        }
        const body = unwrap(await response.json()) as { user: User | null; password_rules?: string };

        return { user: body.user, passwordRules: body.password_rules ?? guest.passwordRules };
    } catch {
        return guest;
    }
}

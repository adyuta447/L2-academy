'use client';

import type { User } from '@/types';
import { useAuth } from './use-auth';

export function useUser(): User {
    const { user } = useAuth();
    if (!user) {
        throw new Error('useUser() was called on a page rendered without a logged-in user.');
    }

    return user;
}

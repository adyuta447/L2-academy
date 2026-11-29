'use client';

import { createContext } from 'react';
import type { ReactNode } from 'react';
import type { AuthState } from '@/lib/auth';

export const AuthContext = createContext<AuthState>({ user: null, passwordRules: 'minlength: 8;' });

interface AuthProviderProps {
    value: AuthState;
    children: ReactNode;
}

export function AuthProvider({ value, children }: AuthProviderProps) {
    return <AuthContext value={value}>{children}</AuthContext>;
}

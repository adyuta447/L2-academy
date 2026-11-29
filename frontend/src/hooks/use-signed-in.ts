'use client';

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { useAuth } from './use-auth';

export function useSignedIn(): boolean {
    return Boolean(useAuth().user);
}

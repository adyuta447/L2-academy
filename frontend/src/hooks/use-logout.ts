'use client';

import { useCallback } from 'react';
import { useMobileNavigation } from '@/hooks/use-mobile-navigation';
import { useVisit } from '@/hooks/use-visit';
import { api } from '@/lib/api/endpoints';

export function useLogout() {
    const cleanup = useMobileNavigation();
    const visit = useVisit();

    return useCallback(() => {
        cleanup();
        void visit('post', api.auth.logout, undefined, { toastOnSuccess: false });
    }, [cleanup, visit]);
}

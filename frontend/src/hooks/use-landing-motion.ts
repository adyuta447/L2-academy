'use client';

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { useEffect } from 'react';
import type { RefObject } from 'react';

export function useLandingMotion(rootRef: RefObject<HTMLElement | null>): void {
    useEffect(() => {
        const root = rootRef.current;
        let cleanup: (() => void) | undefined;
        let cancelled = false;

        if (root) {
            void import('@/lib/landing/motion/start-landing-motion').then(({ startLandingMotion }) => {
                if (!cancelled) {
                    cleanup = startLandingMotion(root);
                }
            });
        }

        return () => {
            cancelled = true;
            cleanup?.();
        };
    }, [rootRef]);
}

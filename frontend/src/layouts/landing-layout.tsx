/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import type { ReactNode } from 'react';
import { useRef } from 'react';
import { preload } from 'react-dom';
import { SiteFooter } from '@/components/organisms/site-footer';
import { SiteHeader } from '@/components/organisms/site-header';
import { useLandingMotion } from '@/hooks/use-landing-motion';
import { useSignedIn } from '@/hooks/use-signed-in';
import type { LandingPage } from '@/types/landing';
import '@/styles/landing.css';

interface LandingLayoutProps {
    page: LandingPage;
    children: ReactNode;
}

export function LandingLayout({ page, children }: LandingLayoutProps) {
    const signedIn = useSignedIn();
    const rootRef = useRef<HTMLDivElement>(null);
    useLandingMotion(rootRef);
    preload('/fonts/landing/jakarta-400_800-normal.woff2', { as: 'font', type: 'font/woff2', crossOrigin: '' });

    return (
        <div ref={rootRef} className="l2 min-h-screen overflow-x-clip">
            <a href="#main" className="l2-skip notch">
                Skip to content
            </a>
            <SiteHeader signedIn={signedIn} current={page} />
            <main id="main">{children}</main>
            <SiteFooter current={page} />
        </div>
    );
}

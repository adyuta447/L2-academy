/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { ReactNode } from 'react';
import { PixelStop } from '@/components/atoms/pixel-stop';

interface PageIntroProps {
    eyebrow: string;
    title: string;
    lead?: string;
    children?: ReactNode;
}

export function PageIntro({ eyebrow, title, lead, children }: PageIntroProps) {
    return (
        <header>
            <p className="l2-pixel text-l2-royal">{eyebrow}</p>
            <h1 className="l2-display mt-3 text-[length:var(--t-l)]">
                <PixelStop text={title} />
            </h1>
            {lead && <p className="mt-3 max-w-[38rem] text-l2-muted">{lead}</p>}
            {children}
        </header>
    );
}

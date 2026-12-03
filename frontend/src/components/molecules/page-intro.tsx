/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { ReactNode } from 'react';
import { PixelStop } from '@/components/atoms/pixel-stop';

interface PageIntroProps {
    eyebrow: string;
    title: string;
    lead?: string;
    children?: ReactNode;
    aside?: ReactNode;
}

export function PageIntro({ eyebrow, title, lead, children, aside }: PageIntroProps) {
    const header = (
        <header>
            <p className="l2-pixel text-l2-royal">{eyebrow}</p>
            <h1 className="l2-display mt-3 text-[length:var(--t-l)]">
                <PixelStop text={title} />
            </h1>
            {lead && <p className="mt-3 max-w-[38rem] text-l2-muted">{lead}</p>}
            {children}
        </header>
    );

    if (!aside) {
        return header;
    }

    return (
        <div className="grid grid-cols-[minmax(0,1fr)] gap-5 lg:grid-cols-[minmax(0,1fr)_19rem] lg:items-end">
            {header}
            {aside}
        </div>
    );
}

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { ReactNode } from 'react';
import type { Sprite } from '@/components/atoms/pixel-art';
import { SpriteTile } from '@/components/atoms/sprite-tile';

interface SectionRowProps {
    sprite: Sprite;
    title: string;
    meta: string;
    children?: ReactNode;
}

export function SectionRow({ sprite, title, meta, children }: SectionRowProps) {
    return (
        <div className="flex items-center gap-3 sm:gap-4">
            <SpriteTile sprite={sprite} size="sm" className="sm:size-9 sm:p-1.5" />
            <div className="min-w-0 flex-1">
                <p className="l2-title font-extrabold sm:text-[1.0625rem]">{title}</p>
                <p className="mt-0.5 text-[0.8125rem] text-l2-muted">{meta}</p>
            </div>
            {children && <div className="shrink-0">{children}</div>}
        </div>
    );
}

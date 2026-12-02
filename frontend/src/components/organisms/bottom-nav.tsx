/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import Link from 'next/link';
import { learnerNav } from '@/components/app-sidebar';
import { SpriteTile } from '@/components/atoms/sprite-tile';
import { useCurrentUrl } from '@/hooks/use-current-url';
import { blog } from '@/routes';

const items = learnerNav.filter((item) => item.href !== blog());

export function BottomNav() {
    const { isCurrentOrParentUrl } = useCurrentUrl();

    return (
        <nav aria-label="Main" className="l2 l2-sidebar fixed inset-x-0 bottom-0 z-40 border-t-2 border-[var(--line)] bg-l2-alice px-2 pt-2 pb-[calc(0.5rem+env(safe-area-inset-bottom))] md:hidden">
            <ul className="grid grid-cols-5 gap-1">
                {items.map((item) => (
                    <li key={item.href}>
                        <Link
                            prefetch
                            href={item.href}
                            aria-current={isCurrentOrParentUrl(item.href) ? 'page' : undefined}
                            className="l2-sidenav-item notch min-h-0! flex-col! justify-center gap-1! px-0.5! py-1.5! text-[0.6875rem]! leading-tight"
                        >
                            <SpriteTile sprite={item.sprite} size="sm" />
                            <span className="max-w-full truncate">{item.title}</span>
                        </Link>
                    </li>
                ))}
            </ul>
        </nav>
    );
}

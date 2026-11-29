'use client';

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import Link from 'next/link';
import type { Sprite } from '@/components/atoms/pixel-art';
import { SpriteTile } from '@/components/atoms/sprite-tile';
import { useSidebar } from '@/components/ui/sidebar';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';

export interface SideNavEntry {
    title: string;
    href: string;
    sprite: Sprite;
}

interface SideNavItemProps extends SideNavEntry {
    active: boolean;
}

export function SideNavItem({ title, href, sprite, active }: SideNavItemProps) {
    const { state, isMobile, setOpenMobile } = useSidebar();
    const link = (
        <Link
            prefetch
            href={href}
            aria-current={active ? 'page' : undefined}
            onClick={() => isMobile && setOpenMobile(false)}
            className="l2-sidenav-item notch group-data-[collapsible=icon]:size-11 group-data-[collapsible=icon]:justify-center group-data-[collapsible=icon]:p-0"
        >
            <SpriteTile sprite={sprite} />
            <span className="truncate group-data-[collapsible=icon]:sr-only">{title}</span>
        </Link>
    );

    return (
        <li>
            {state === 'collapsed' && !isMobile ? (
                <Tooltip>
                    <TooltipTrigger asChild>{link}</TooltipTrigger>
                    <TooltipContent side="right">{title}</TooltipContent>
                </Tooltip>
            ) : (
                link
            )}
        </li>
    );
}

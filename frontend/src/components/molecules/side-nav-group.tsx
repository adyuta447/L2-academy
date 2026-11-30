'use client';

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { SideNavItem } from '@/components/molecules/side-nav-item';
import type { SideNavEntry } from '@/components/molecules/side-nav-item';
import { useCurrentUrl } from '@/hooks/use-current-url';
import { cn } from '@/lib/utils';

interface SideNavGroupProps {
    label: string;
    items: SideNavEntry[];
    showLabel?: boolean;
    className?: string;
}

export function SideNavGroup({ label, items, showLabel = false, className }: SideNavGroupProps) {
    const { isCurrentOrParentUrl } = useCurrentUrl();

    return (
        <nav aria-label={label} className={cn('px-3 group-data-[collapsible=icon]:px-0', className)}>
            {showLabel && <p className="l2-pixel mb-2 px-2 text-l2-muted group-data-[collapsible=icon]:sr-only">{label}</p>}
            <ul className="flex flex-col gap-1.5 group-data-[collapsible=icon]:items-center">
                {items.map((item) => (
                    <SideNavItem key={item.href} {...item} active={isCurrentOrParentUrl(item.href)} />
                ))}
            </ul>
        </nav>
    );
}

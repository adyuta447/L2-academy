'use client';

import Link from 'next/link';
import {
    SidebarGroup,
    SidebarMenu,
    SidebarMenuButton,
    SidebarMenuItem,
} from '@/components/ui/sidebar';
import { useCurrentUrl } from '@/hooks/use-current-url';
import { cn } from '@/lib/utils';
import type { NavItem } from '@/types';

export function NavMain({ items }: { items: NavItem[] }) {
    const { isCurrentUrl } = useCurrentUrl();

    return (
        <SidebarGroup className="px-3 py-1 group-data-[collapsible=icon]:px-0">
            <SidebarMenu className="gap-1 group-data-[collapsible=icon]:items-center group-data-[collapsible=icon]:gap-2">
                {items.map((item) => {
                    const isActive = isCurrentUrl(item.href);

                    return (
                        <SidebarMenuItem
                            key={item.title}
                            className="flex w-full justify-center"
                        >
                            <SidebarMenuButton
                                asChild
                                isActive={isActive}
                                className={cn(
                                    'h-10 w-full justify-start gap-3 rounded-lg px-3 text-sm',
                                    'group-data-[collapsible=icon]:size-10! group-data-[collapsible=icon]:justify-center group-data-[collapsible=icon]:rounded-lg group-data-[collapsible=icon]:p-0!',
                                    isActive
                                        ? 'bg-blue-50/80 font-semibold text-[#2563EB] dark:bg-blue-950/40 dark:text-blue-400'
                                        : 'font-medium text-slate-600 dark:text-slate-400',
                                )}
                            >
                                <Link
                                    href={item.href}
                                    prefetch
                                    className="flex w-full items-center gap-3 group-data-[collapsible=icon]:justify-center group-data-[collapsible=icon]:gap-0"
                                >
                                    {item.icon && (
                                        <item.icon
                                            className={cn(
                                                'size-4.5 shrink-0 stroke-[1.75]',
                                                isActive
                                                    ? 'text-[#2563EB] dark:text-blue-400'
                                                    : 'text-slate-500 dark:text-slate-400',
                                            )}
                                        />
                                    )}
                                    <span className="truncate group-data-[collapsible=icon]:hidden">
                                        {item.title}
                                    </span>
                                </Link>
                            </SidebarMenuButton>
                        </SidebarMenuItem>
                    );
                })}
            </SidebarMenu>
        </SidebarGroup>
    );
}

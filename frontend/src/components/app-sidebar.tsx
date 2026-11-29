'use client';

import Link from 'next/link';
import { useAuth } from '@/hooks/use-auth';
import {
    BarChart3,
    BookOpen,
    FolderKanban,
    LayoutGrid,
    PlusCircle,
    User,
} from 'lucide-react';
import AppLogo from '@/components/app-logo';
import { NavMain } from '@/components/nav-main';
import { NavUser } from '@/components/nav-user';
import {
    Sidebar,
    SidebarContent,
    SidebarFooter,
    SidebarGroup,
    SidebarGroupLabel,
    SidebarHeader,
    SidebarMenu,
    SidebarMenuButton,
    SidebarMenuItem,
} from '@/components/ui/sidebar';
import { useCurrentUrl } from '@/hooks/use-current-url';
import { cn } from '@/lib/utils';
import type { NavItem } from '@/types';
import { adminTryoutsCreate, adminTryoutsIndex, dashboard, profileEdit, tryoutHistory, tryoutIndex } from '@/routes';

const studentNavItems: NavItem[] = [
    {
        title: 'Beranda',
        href: dashboard(),
        icon: LayoutGrid,
    },
    {
        title: 'Paket Try Out',
        href: tryoutIndex(),
        icon: BookOpen,
    },
    {
        title: 'Riwayat & Skor',
        href: tryoutHistory(),
        icon: BarChart3,
    },
    {
        title: 'Profil & Target PTN',
        href: profileEdit(),
        icon: User,
    },
];

const adminNavItems: NavItem[] = [
    {
        title: 'Kelola Try Out',
        href: adminTryoutsIndex(),
        icon: FolderKanban,
    },
    {
        title: 'Buat Paket Baru',
        href: adminTryoutsCreate(),
        icon: PlusCircle,
    },
];

export function AppSidebar() {
    const auth = useAuth();
    const { isCurrentUrl } = useCurrentUrl();
    const isAdmin = auth?.user?.role === 'admin';

    return (
        <Sidebar
            collapsible="icon"
            className="border-r border-slate-200 bg-white dark:border-neutral-800 dark:bg-neutral-950"
        >
            <SidebarHeader className="border-b border-slate-100 px-4 py-3.5 group-data-[collapsible=icon]:px-0 dark:border-neutral-800/80">
                <SidebarMenu className="group-data-[collapsible=icon]:items-center">
                    <SidebarMenuItem className="flex w-full justify-start group-data-[collapsible=icon]:justify-center">
                        <SidebarMenuButton
                            size="lg"
                            asChild
                            className="h-auto p-0 hover:bg-transparent active:bg-transparent group-data-[collapsible=icon]:size-auto group-data-[collapsible=icon]:justify-center group-data-[collapsible=icon]:p-0"
                        >
                            <Link
                                href={dashboard()}
                                prefetch
                                className="flex items-center"
                            >
                                <AppLogo />
                            </Link>
                        </SidebarMenuButton>
                    </SidebarMenuItem>
                </SidebarMenu>
            </SidebarHeader>

            <SidebarContent className="px-1 py-3 group-data-[collapsible=icon]:px-0">
                <NavMain items={studentNavItems} />

                {isAdmin && (
                    <SidebarGroup className="mt-3 border-t border-slate-100 px-3 pt-3 group-data-[collapsible=icon]:px-0 dark:border-neutral-800">
                        <SidebarGroupLabel className="px-3 text-[11px] font-semibold tracking-wider text-slate-400 uppercase group-data-[collapsible=icon]:hidden">
                            Administrator
                        </SidebarGroupLabel>
                        <SidebarMenu className="mt-1 gap-1 group-data-[collapsible=icon]:items-center group-data-[collapsible=icon]:gap-2">
                            {adminNavItems.map((item) => {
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
                )}
            </SidebarContent>

            <SidebarFooter className="border-t border-slate-100 p-2.5 group-data-[collapsible=icon]:flex group-data-[collapsible=icon]:justify-center group-data-[collapsible=icon]:p-2 dark:border-neutral-800">
                <NavUser />
            </SidebarFooter>
        </Sidebar>
    );
}

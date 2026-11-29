'use client';

import { useAuth } from '@/hooks/use-auth';
import { ChevronUp } from 'lucide-react';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
    SidebarMenu,
    SidebarMenuButton,
    SidebarMenuItem,
    useSidebar,
} from '@/components/ui/sidebar';
import { UserMenuContent } from '@/components/user-menu-content';
import { useInitials } from '@/hooks/use-initials';
import { useIsMobile } from '@/hooks/use-mobile';

export function NavUser() {
    const auth = useAuth();
    const { state } = useSidebar();
    const isMobile = useIsMobile();
    const getInitials = useInitials();

    if (!auth.user) {
        return null;
    }

    return (
        <SidebarMenu className="group-data-[collapsible=icon]:items-center">
            <SidebarMenuItem className="flex w-full justify-center">
                <DropdownMenu>
                    <DropdownMenuTrigger asChild>
                        <SidebarMenuButton
                            size="lg"
                            className="h-12 w-full justify-start gap-2.5 rounded-lg px-2 text-sidebar-foreground data-[state=open]:bg-slate-100 dark:data-[state=open]:bg-neutral-800 group-data-[collapsible=icon]:size-10! group-data-[collapsible=icon]:justify-center group-data-[collapsible=icon]:rounded-full group-data-[collapsible=icon]:p-0!"
                            data-test="sidebar-menu-button"
                        >
                            <Avatar className="size-8 shrink-0 overflow-hidden rounded-full border border-slate-200 dark:border-neutral-700">
                                <AvatarImage src={auth.user.avatar ?? undefined} alt={auth.user.name} />
                                <AvatarFallback className="rounded-full bg-slate-100 text-xs font-semibold text-slate-700 dark:bg-neutral-800 dark:text-white">
                                    {getInitials(auth.user.name)}
                                </AvatarFallback>
                            </Avatar>
                            <div className="grid flex-1 text-left text-sm leading-tight group-data-[collapsible=icon]:hidden">
                                <span className="truncate text-xs font-semibold text-slate-900 dark:text-white">
                                    {auth.user.name}
                                </span>
                                <span className="truncate text-[11px] text-slate-500 dark:text-slate-400">
                                    {auth.user.email}
                                </span>
                            </div>
                            <ChevronUp className="ml-auto size-4 shrink-0 text-slate-400 group-data-[collapsible=icon]:hidden" />
                        </SidebarMenuButton>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent
                        className="w-(--radix-dropdown-menu-trigger-width) min-w-56 rounded-lg"
                        align="end"
                        side={
                            isMobile
                                ? 'bottom'
                                : state === 'collapsed'
                                  ? 'right'
                                  : 'top'
                        }
                    >
                        <UserMenuContent user={auth.user} />
                    </DropdownMenuContent>
                </DropdownMenu>
            </SidebarMenuItem>
        </SidebarMenu>
    );
}

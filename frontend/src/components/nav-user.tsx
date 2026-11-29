'use client';

import { UserChip } from '@/components/molecules/user-chip';
import { DropdownMenu, DropdownMenuContent, DropdownMenuTrigger } from '@/components/ui/dropdown-menu';
import { useSidebar } from '@/components/ui/sidebar';
import { UserMenuContent } from '@/components/user-menu-content';
import { useAuth } from '@/hooks/use-auth';
import { useInitials } from '@/hooks/use-initials';

export function NavUser() {
    const { user } = useAuth();
    const { state, isMobile } = useSidebar();
    const getInitials = useInitials();

    if (!user) {
        return null;
    }

    return (
        <DropdownMenu>
            <DropdownMenuTrigger asChild>
                <UserChip name={user.name} email={user.email} initials={getInitials(user.name)} avatar={user.avatar} aria-label={`Account menu for ${user.name}`} />
            </DropdownMenuTrigger>
            <DropdownMenuContent
                className="l2 notch-2 grid w-(--radix-dropdown-menu-trigger-width) min-w-56 gap-1 border-0 bg-white p-2 shadow-[inset_0_0_0_2px_var(--ink),0_var(--px)_0_0_var(--ink)]"
                align="end"
                side={isMobile ? 'bottom' : state === 'collapsed' ? 'right' : 'top'}
            >
                <UserMenuContent />
            </DropdownMenuContent>
        </DropdownMenu>
    );
}

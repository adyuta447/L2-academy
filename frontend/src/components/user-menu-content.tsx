'use client';

import Link from 'next/link';
import { LogOut, Moon, Settings, Sun } from 'lucide-react';
import {
    DropdownMenuGroup,
    DropdownMenuItem,
    DropdownMenuLabel,
    DropdownMenuSeparator,
} from '@/components/ui/dropdown-menu';
import { UserInfo } from '@/components/user-info';
import { useAppearance } from '@/hooks/use-appearance';
import { useMobileNavigation } from '@/hooks/use-mobile-navigation';
import { useVisit } from '@/hooks/use-visit';
import { api } from '@/lib/api/endpoints';
import { cn } from '@/lib/utils';
import type { User } from '@/types';
import { profileEdit } from '@/routes';

type Props = {
    user: User;
};

export function UserMenuContent({ user }: Props) {
    const cleanup = useMobileNavigation();
    const { resolvedAppearance, updateAppearance } = useAppearance();

    const visit = useVisit();

    const handleLogout = () => {
        cleanup();
        void visit('post', api.auth.logout, undefined, { toastOnSuccess: false });
    };

    const isDark = resolvedAppearance === 'dark';

    const toggleTheme = () => {
        updateAppearance(isDark ? 'light' : 'dark');
    };

    return (
        <>
            <DropdownMenuLabel className="p-0 font-normal">
                <div className="flex items-center gap-2 px-1 py-1.5 text-left text-sm">
                    <UserInfo user={user} showEmail={true} />
                </div>
            </DropdownMenuLabel>
            <DropdownMenuSeparator />
            <DropdownMenuGroup>
                <DropdownMenuItem asChild>
                    <Link
                        className="block w-full cursor-pointer"
                        href={profileEdit()}
                        prefetch
                        onClick={cleanup}
                    >
                        <Settings className="mr-2" />
                        Edit Profil & Target PTN
                    </Link>
                </DropdownMenuItem>
                <DropdownMenuItem
                    className="flex w-full cursor-pointer items-center justify-between"
                    onClick={toggleTheme}
                    onSelect={(e) => e.preventDefault()}
                >
                    <div className="flex items-center">
                        {isDark ? (
                            <Moon className="mr-2 size-4 text-sky-400" />
                        ) : (
                            <Sun className="mr-2 size-4 text-amber-500" />
                        )}
                        <span>{isDark ? 'Dark Mode' : 'Light Mode'}</span>
                    </div>
                    <div
                        className={cn(
                            'relative inline-flex h-5 w-9 shrink-0 items-center rounded-full transition-colors',
                            isDark
                                ? 'border border-neutral-700 bg-neutral-800'
                                : 'bg-neutral-200',
                        )}
                    >
                        <span
                            className={cn(
                                'pointer-events-none block size-3.5 rounded-full bg-white shadow-xs transition-transform',
                                isDark ? 'translate-x-4.5' : 'translate-x-0.5',
                            )}
                        />
                    </div>
                </DropdownMenuItem>
            </DropdownMenuGroup>
            <DropdownMenuSeparator />
            <DropdownMenuItem asChild>
                <button
                    type="button"
                    className="block w-full cursor-pointer"
                    onClick={handleLogout}
                    data-test="logout-button"
                >
                    <LogOut className="mr-2" />
                    Log out
                </button>
            </DropdownMenuItem>
        </>
    );
}

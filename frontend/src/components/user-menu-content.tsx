'use client';

import Link from 'next/link';
import { arrow, learner } from '@/components/atoms/pixel-art';
import { SpriteTile } from '@/components/atoms/sprite-tile';
import { DropdownMenuItem } from '@/components/ui/dropdown-menu';
import { useMobileNavigation } from '@/hooks/use-mobile-navigation';
import { useVisit } from '@/hooks/use-visit';
import { api } from '@/lib/api/endpoints';
import { profileEdit } from '@/routes';

const itemClass = 'l2-sidenav-item notch w-full cursor-pointer rounded-none text-[0.9375rem] focus:bg-l2-alice focus:text-l2-indigo';

export function UserMenuContent() {
    const cleanup = useMobileNavigation();
    const visit = useVisit();

    const handleLogout = () => {
        cleanup();
        void visit('post', api.auth.logout, undefined, { toastOnSuccess: false });
    };

    return (
        <>
            <DropdownMenuItem asChild className={itemClass}>
                <Link href={profileEdit()} prefetch onClick={cleanup}>
                    <SpriteTile sprite={learner} size="sm" />
                    Profile
                </Link>
            </DropdownMenuItem>
            <DropdownMenuItem asChild className={itemClass}>
                <button type="button" onClick={handleLogout} data-test="logout-button">
                    <SpriteTile sprite={arrow} size="sm" />
                    Log out
                </button>
            </DropdownMenuItem>
        </>
    );
}

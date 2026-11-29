/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import Image from 'next/image';
import { ChevronsUpDown } from 'lucide-react';
import type { ComponentProps } from 'react';
import { cn } from '@/lib/utils';

interface UserChipProps extends ComponentProps<'button'> {
    name: string;
    email: string;
    initials: string;
    avatar?: string | null;
}

export function UserChip({ name, email, initials, avatar, className, ...props }: UserChipProps) {
    return (
        <button
            type="button"
            className={cn(
                'l2-sidenav-item notch w-full text-left group-data-[collapsible=icon]:size-11 group-data-[collapsible=icon]:justify-center group-data-[collapsible=icon]:p-0',
                className,
            )}
            {...props}
        >
            <span className="l2-tile notch l2-pixel size-9 overflow-hidden text-l2-royal" aria-hidden="true">
                {avatar ? <Image src={avatar} alt="" width={36} height={36} unoptimized className="size-full object-cover" /> : initials}
            </span>
            <span className="min-w-0 flex-1 group-data-[collapsible=icon]:sr-only">
                <span className="block truncate">{name}</span>
                <span className="block truncate font-body text-[0.8125rem] font-normal text-l2-muted">{email}</span>
            </span>
            <ChevronsUpDown className="size-4 shrink-0 text-l2-muted group-data-[collapsible=icon]:hidden" aria-hidden="true" />
        </button>
    );
}

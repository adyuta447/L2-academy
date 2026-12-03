/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import Image from 'next/image';
import type { ChangeEvent } from 'react';
import { PixelButton } from '@/components/atoms/pixel-button';
import { StatusTag } from '@/components/atoms/status-tag';
import { useInitials } from '@/hooks/use-initials';
import { useLogout } from '@/hooks/use-logout';
import { useVisit } from '@/hooks/use-visit';
import { api } from '@/lib/api/endpoints';
import { formatDate } from '@/lib/dashboard/format';
import type { User } from '@/types';
import type { ProfileData } from '@/types/profile';

interface ProfileSummaryProps extends ProfileData {
    user: User;
}

export function ProfileSummary({ user, level, access }: ProfileSummaryProps) {
    const getInitials = useInitials();
    const visit = useVisit();
    const logout = useLogout();

    const uploadAvatar = (event: ChangeEvent<HTMLInputElement>) => {
        const file = event.target.files?.[0];
        if (!file) {
            return;
        }
        const body = new FormData();
        body.append('avatar', file);
        void visit('post', api.profile.avatar, body);
        event.target.value = '';
    };

    return (
        <section aria-label="Account summary" className="notch-2 px-outline flex flex-col items-start bg-white p-5 sm:p-8">
            <div className="l2-tile notch-2 l2-display size-24 overflow-hidden text-[2rem] text-l2-royal">
                {user.avatar ? <Image src={user.avatar} alt={`Profile photo of ${user.name}`} width={96} height={96} unoptimized className="size-full object-cover" /> : <span aria-hidden="true">{getInitials(user.name)}</span>}
            </div>
            <div className="mt-4 flex flex-wrap gap-3">
                <label className="l2-btn l2-btn--ghost l2-btn--sm notch cursor-pointer focus-within:outline-3 focus-within:outline-[var(--focus)]">
                    {user.avatar ? 'Change photo' : 'Add photo'}
                    <input type="file" accept="image/png,image/jpeg,image/webp" className="sr-only" onChange={uploadAvatar} />
                </label>
                {user.avatar && (
                    <PixelButton variant="ghost" size="sm" onClick={() => void visit('delete', api.profile.avatar)}>
                        Remove
                    </PixelButton>
                )}
            </div>

            <h2 className="l2-title mt-6 text-[length:var(--t-m)] font-extrabold break-words">{user.name}</h2>
            <p className="text-[0.9375rem] break-all text-l2-muted">{user.email}</p>

            <dl className="mt-6 grid w-full gap-4 border-t-2 border-[var(--line)] pt-6">
                <div className="flex items-center justify-between gap-3">
                    <dt className="l2-pixel text-l2-muted">Level</dt>
                    <dd>{level ? <StatusTag tone="royal">{level}</StatusTag> : <span className="text-[0.9375rem]">Not placed yet</span>}</dd>
                </div>
                <div className="flex items-center justify-between gap-3">
                    <dt className="l2-pixel text-l2-muted">Plan</dt>
                    <dd>
                        {access ? (
                            <StatusTag tone={access.kind === 'private_class' ? 'purple' : 'turquoise'}>{access.kind === 'private_class' ? access.class_name : access.plan}</StatusTag>
                        ) : (
                            <span className="text-[0.9375rem]">No active plan</span>
                        )}
                    </dd>
                </div>
                {access && (
                    <div className="flex items-center justify-between gap-3">
                        <dt className="l2-pixel text-l2-muted">Active until</dt>
                        <dd className="text-[0.9375rem] font-semibold">{formatDate(access.ends_at)}</dd>
                    </div>
                )}
            </dl>

            <PixelButton variant="ghost" size="sm" onClick={logout} className="mt-6 w-full md:hidden">
                Log out
            </PixelButton>
        </section>
    );
}

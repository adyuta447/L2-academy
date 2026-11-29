'use client';

import { PixelStop } from '@/components/atoms/pixel-stop';
import { DeleteAccount } from '@/components/organisms/delete-account';
import { PasswordForm } from '@/components/organisms/password-form';
import { ProfileDetailsForm } from '@/components/organisms/profile-details-form';
import { ProfileSummary } from '@/components/organisms/profile-summary';
import { useUser } from '@/hooks/use-user';
import type { ProfileData } from '@/types/profile';
import '@/styles/landing.css';

export default function Profile({ level = null, access = null }: Partial<ProfileData>) {
    const user = useUser();

    return (
        <div className="l2 l2-auth flex-1 bg-l2-alice px-4 py-6 sm:px-6 lg:px-8 lg:py-8">
            <div className="mx-auto max-w-[1200px]">
                <p className="l2-pixel text-l2-royal">Account</p>
                <h1 className="l2-display mt-3 text-[length:var(--t-l)]">
                    <PixelStop text="Your profile." />
                </h1>
                <p className="mt-3 max-w-[38rem] text-l2-muted">Keep your details current so reports and certificates carry the right name.</p>

                <div className="mt-8 grid items-start gap-6 lg:grid-cols-[minmax(0,20rem)_minmax(0,1fr)]">
                    <div className="lg:sticky lg:top-6">
                        <ProfileSummary user={user} level={level} access={access} />
                    </div>
                    <div className="grid gap-6">
                        <ProfileDetailsForm user={user} />
                        <PasswordForm />
                        <DeleteAccount />
                    </div>
                </div>
            </div>
        </div>
    );
}

'use client';

import { PageIntro } from '@/components/molecules/page-intro';
import { DeleteAccount } from '@/components/organisms/delete-account';
import { PasswordForm } from '@/components/organisms/password-form';
import { ProfileDetailsForm } from '@/components/organisms/profile-details-form';
import { ProfileSummary } from '@/components/organisms/profile-summary';
import { AppPage } from '@/components/templates/app-page';
import { useUser } from '@/hooks/use-user';
import type { ProfileData } from '@/types/profile';

export default function Profile({ level = null, access = null }: Partial<ProfileData>) {
    const user = useUser();

    return (
        <AppPage className="l2-auth">
            <PageIntro eyebrow="Account" title="Your profile." lead="Keep your details current so reports and certificates carry the right name." />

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
        </AppPage>
    );
}

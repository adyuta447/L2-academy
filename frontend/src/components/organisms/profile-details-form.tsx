/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { PixelButton } from '@/components/atoms/pixel-button';
import { Form } from '@/components/form';
import { FormActions } from '@/components/molecules/form-actions';
import { FormField } from '@/components/molecules/form-field';
import { Panel } from '@/components/molecules/panel';
import { useVisit } from '@/hooks/use-visit';
import { api } from '@/lib/api/endpoints';
import type { User } from '@/types';

export function ProfileDetailsForm({ user }: { user: User }) {
    const visit = useVisit();

    return (
        <Panel id="details-title" title="Personal details" description="Your name appears on certificates and mock test reports.">
            <Form action={api.profile.update} method="patch" className="grid gap-5">
                {({ processing, errors, recentlySuccessful }) => (
                    <>
                        <div className="grid gap-5 sm:grid-cols-2">
                            <FormField label="Full name" name="name" defaultValue={user.name} error={errors.name} required autoComplete="name" />
                            <FormField label="Username" name="username" defaultValue={user.username ?? ''} error={errors.username} autoComplete="username" />
                            <FormField label="Email address" name="email" type="email" defaultValue={user.email} error={errors.email} required autoComplete="email" />
                            <FormField label="Phone number" name="phone_number" type="tel" defaultValue={user.phone_number ?? ''} error={errors.phone_number} autoComplete="tel" />
                        </div>
                        <FormField label="Current password" name="current_password" type="password" error={errors.current_password} autoComplete="current-password" hint="Only needed when you change your email address." />
                        <FormField label="About you" name="bio" multiline defaultValue={user.bio ?? ''} error={errors.bio} hint="Optional. A line or two about why you are learning English." />

                        {!user.email_verified_at && (
                            <div className="notch flex flex-wrap items-center justify-between gap-3 bg-l2-alice p-4">
                                <p className="text-[0.9375rem]">Your email address is not verified yet.</p>
                                <PixelButton variant="ghost" size="sm" onClick={() => void visit('post', api.auth.verificationNotification)}>
                                    Send verification link
                                </PixelButton>
                            </div>
                        )}

                        <FormActions label="Save details" processing={processing} saved={recentlySuccessful} />
                    </>
                )}
            </Form>
        </Panel>
    );
}

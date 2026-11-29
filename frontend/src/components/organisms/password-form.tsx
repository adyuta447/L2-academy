/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { Form } from '@/components/form';
import { FormActions } from '@/components/molecules/form-actions';
import { FormField } from '@/components/molecules/form-field';
import { Panel } from '@/components/molecules/panel';
import { api } from '@/lib/api/endpoints';

export function PasswordForm() {
    return (
        <Panel
            id="password-title"
            title="Password"
            description="One account works on one device at a time. Signing in somewhere new signs you out everywhere else."
        >
            <Form action={api.settings.password} method="put" resetOnSuccess resetOnError={['current_password', 'password', 'password_confirmation']} className="grid gap-5">
                {({ processing, errors, recentlySuccessful }) => (
                    <>
                        <FormField label="Current password" name="current_password" type="password" error={errors.current_password} required autoComplete="current-password" />
                        <div className="grid gap-5 sm:grid-cols-2">
                            <FormField label="New password" name="password" type="password" error={errors.password} required autoComplete="new-password" minLength={8} />
                            <FormField label="Confirm new password" name="password_confirmation" type="password" error={errors.password_confirmation} required autoComplete="new-password" />
                        </div>
                        <FormActions label="Update password" processing={processing} saved={recentlySuccessful} />
                    </>
                )}
            </Form>
        </Panel>
    );
}

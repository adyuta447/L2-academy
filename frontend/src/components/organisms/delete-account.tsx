/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { PixelButton } from '@/components/atoms/pixel-button';
import { Form } from '@/components/form';
import { FormActions } from '@/components/molecules/form-actions';
import { FormField } from '@/components/molecules/form-field';
import { Panel } from '@/components/molecules/panel';
import { Dialog, DialogClose, DialogContent, DialogDescription, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { api } from '@/lib/api/endpoints';

export function DeleteAccount() {
    return (
        <Panel id="delete-title" tone="danger" title="Delete account" description="Your progress, streak, results and plan are removed for good. This cannot be undone.">
            <Dialog>
                <DialogTrigger asChild>
                    <PixelButton variant="danger">Delete my account</PixelButton>
                </DialogTrigger>
                <DialogContent className="l2 l2-auth notch-2 border-0 shadow-[inset_0_0_0_2px_var(--ink),0_var(--px)_0_0_var(--ink)] sm:max-w-md">
                    <DialogTitle className="l2-title text-[length:var(--t-m)] font-extrabold">Delete your account?</DialogTitle>
                    <DialogDescription className="text-[0.9375rem] text-l2-muted">Enter your password to confirm. Everything tied to this account is deleted right away.</DialogDescription>
                    <Form action={api.profile.destroy} method="delete" resetOnError={['password']} className="mt-2 grid gap-5">
                        {({ processing, errors }) => (
                            <>
                                <FormField label="Password" name="password" type="password" error={errors.password} required autoComplete="current-password" />
                                <div className="flex flex-wrap items-center gap-3">
                                    <FormActions label="Delete account" processing={processing} variant="danger" />
                                    <DialogClose asChild>
                                        <PixelButton variant="ghost">Keep my account</PixelButton>
                                    </DialogClose>
                                </div>
                            </>
                        )}
                    </Form>
                </DialogContent>
            </Dialog>
        </Panel>
    );
}

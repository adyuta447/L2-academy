'use client';

import { useState } from 'react';
import { Form } from '@/components/form';
import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';
import { useVisit } from '@/hooks/use-visit';
import { api } from '@/lib/api/endpoints';

export default function VerifyEmail({ status }: { status?: string }) {
    const [linkSent, setLinkSent] = useState(status === 'verification-link-sent');
    const visit = useVisit();

    return (
        <>

            {linkSent && (
                <div className="mb-4 text-center text-sm font-medium text-green-600">
                    A new verification link has been sent to the email address
                    you provided during registration.
                </div>
            )}

            <Form action={api.auth.verificationNotification} onSuccess={() => setLinkSent(true)} className="space-y-6 text-center">
                {({ processing }) => (
                    <>
                        <Button disabled={processing} variant="secondary">
                            {processing && <Spinner />}
                            Resend verification email
                        </Button>

                        <button
                            type="button"
                            onClick={() => void visit('post', api.auth.logout)}
                            className="mx-auto block text-sm text-foreground underline decoration-neutral-300 underline-offset-4 transition-colors duration-300 ease-out hover:decoration-current! dark:decoration-neutral-500"
                        >
                            Log out
                        </button>
                    </>
                )}
            </Form>
        </>
    );
}


import type { Metadata } from 'next';
import ResetPassword from '@/components/pages/auth/reset-password';
import AuthLayout from '@/layouts/auth-layout';
import { getAuth } from '@/lib/auth';

export const metadata: Metadata = { title: 'Reset password' };

export default async function Page({ params, searchParams }: PageProps<'/reset-password/[token]'>) {
    const [{ token }, query, { passwordRules }] = await Promise.all([params, searchParams, getAuth()]);
    const email = typeof query.email === 'string' ? query.email : '';

    return (
        <AuthLayout title="Reset password" description="Please enter your new password below">
            <ResetPassword token={token} email={email} passwordRules={passwordRules} />
        </AuthLayout>
    );
}

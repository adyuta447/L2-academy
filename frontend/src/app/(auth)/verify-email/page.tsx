import type { Metadata } from 'next';
import { redirect } from 'next/navigation';
import VerifyEmail from '@/components/pages/auth/verify-email';
import AuthLayout from '@/layouts/auth-layout';
import { getAuth } from '@/lib/auth';
import { dashboard, login } from '@/routes';

export const metadata: Metadata = { title: 'Email verification' };

export default async function Page() {
    const { user } = await getAuth();
    if (!user) {
        redirect(login());
    }
    if (user.email_verified_at) {
        redirect(dashboard());
    }

    return (
        <AuthLayout title="Email verification" description="Please verify your email address by clicking on the link we just emailed to you.">
            <VerifyEmail />
        </AuthLayout>
    );
}

import type { Metadata } from 'next';
import { redirect } from 'next/navigation';
import ForgotPassword from '@/components/pages/auth/forgot-password';
import AuthLayout from '@/layouts/auth-layout';
import { getAuth } from '@/lib/auth';
import { dashboard } from '@/routes';

export const metadata: Metadata = { title: 'Forgot password' };

export default async function Page() {
    const { user } = await getAuth();
    if (user) {
        redirect(dashboard());
    }

    return (
        <AuthLayout title="Forgot password" description="Enter your email to receive a password reset link">
            <ForgotPassword />
        </AuthLayout>
    );
}

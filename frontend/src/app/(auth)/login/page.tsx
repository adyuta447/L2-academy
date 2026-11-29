import type { Metadata } from 'next';
import { redirect } from 'next/navigation';
import Login from '@/components/pages/auth/login';
import AuthLayout from '@/layouts/auth-layout';
import { getAuth } from '@/lib/auth';
import { dashboard } from '@/routes';

export const metadata: Metadata = { title: 'Log in' };

export default async function Page() {
    const { user } = await getAuth();
    if (user) {
        redirect(dashboard());
    }

    return (
        <AuthLayout title="Log in to your account" description="Enter your email and password below to log in">
            <Login canResetPassword />
        </AuthLayout>
    );
}

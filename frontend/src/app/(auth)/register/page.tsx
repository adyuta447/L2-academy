import type { Metadata } from 'next';
import { redirect } from 'next/navigation';
import Register from '@/components/pages/auth/register';
import AuthLayout from '@/layouts/auth-layout';
import { getAuth } from '@/lib/auth';
import { dashboard } from '@/routes';

export const metadata: Metadata = { title: 'Register' };

export default async function Page() {
    const { user, passwordRules } = await getAuth();
    if (user) {
        redirect(dashboard());
    }

    return (
        <AuthLayout title="Create an account" description="Enter your details below to create your account">
            <Register passwordRules={passwordRules} />
        </AuthLayout>
    );
}

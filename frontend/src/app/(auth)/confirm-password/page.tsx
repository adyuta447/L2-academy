import type { Metadata } from 'next';
import { redirect } from 'next/navigation';
import ConfirmPassword from '@/components/pages/auth/confirm-password';
import AuthLayout from '@/layouts/auth-layout';
import { getAuth } from '@/lib/auth';
import { login } from '@/routes';

export const metadata: Metadata = { title: 'Confirm password' };

export default async function Page() {
    const { user } = await getAuth();
    if (!user) {
        redirect(login());
    }

    return (
        <AuthLayout title="Confirm password" description="This is a secure area of the application. Please confirm your password before continuing.">
            <ConfirmPassword />
        </AuthLayout>
    );
}

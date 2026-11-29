import { redirect } from 'next/navigation';
import { getAuth } from '@/lib/auth';
import { login } from '@/routes';

export default async function AuthenticatedLayout({ children }: LayoutProps<'/'>) {
    const { user } = await getAuth();
    if (!user) {
        redirect(login());
    }

    return children;
}

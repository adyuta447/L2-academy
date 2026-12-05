import { notFound } from 'next/navigation';
import { getAuth } from '@/lib/auth';
import { can } from '@/lib/permissions';

export default async function AdminLayout({ children }: LayoutProps<'/admin'>) {
    const { user } = await getAuth();
    if (!can(user, 'manage-content')) {
        notFound();
    }

    return children;
}

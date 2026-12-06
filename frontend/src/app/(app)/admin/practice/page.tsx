import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import AdminPractice from '@/components/pages/admin-practice';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { adminPractice, dashboard } from '@/routes';
import type { AdminPracticeSetView } from '@/types/admin';

export const metadata: Metadata = { title: 'Practice sets, Admin' };

export default async function Page() {
    const { sets } = await apiGet<{ sets: AdminPracticeSetView[] }>(api.admin.practiceSets);

    return (
        <AppLayout breadcrumbs={[{ title: 'Dashboard', href: dashboard() }, { title: 'Practice sets', href: adminPractice() }]}>
            <AdminPractice sets={sets} />
        </AppLayout>
    );
}

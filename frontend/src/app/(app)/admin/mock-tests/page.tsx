import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import AdminMockTests from '@/components/pages/admin-mock-tests';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { adminMockTests, dashboard } from '@/routes';
import type { AdminItem } from '@/types/admin';

export const metadata: Metadata = { title: 'Mock tests, Admin' };

export default async function Page() {
    const data = await apiGet<{ items: AdminItem[] }>(api.admin.mockTests);

    return (
        <AppLayout breadcrumbs={[{ title: 'Dashboard', href: dashboard() }, { title: 'Mock tests', href: adminMockTests() }]}>
            <AdminMockTests {...data} />
        </AppLayout>
    );
}

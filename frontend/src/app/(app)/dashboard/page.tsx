import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import Dashboard from '@/components/pages/dashboard';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { dashboard } from '@/routes';
import type { AdminOverviewData, DashboardData } from '@/types/dashboard';

export const metadata: Metadata = { title: 'Dashboard' };

export default async function Page() {
    const data = await apiGet<DashboardData>(api.dashboard);
    const overview = data.admin ? await apiGet<AdminOverviewData>(api.admin.summary) : null;

    return (
        <AppLayout breadcrumbs={[{ title: 'Dashboard', href: dashboard() }]}>
            <Dashboard {...data} overview={overview} />
        </AppLayout>
    );
}

import type { ComponentProps } from 'react';
import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import Dashboard from '@/components/pages/dashboard';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { dashboard } from '@/routes';

export const metadata: Metadata = { title: 'Dashboard' };

export default async function Page() {
    const props = await apiGet<ComponentProps<typeof Dashboard>>(api.dashboard);

    return (
        <AppLayout breadcrumbs={[{ title: 'Dashboard', href: dashboard() }]}>
            <Dashboard {...props} />
        </AppLayout>
    );
}

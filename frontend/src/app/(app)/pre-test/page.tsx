import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import PreTest from '@/components/pages/pre-test';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { dashboard, preTest } from '@/routes';
import type { PreTestState } from '@/types/pre-test';

export const metadata: Metadata = { title: 'Pre-test' };

export default async function Page() {
    const state = await apiGet<PreTestState>(api.preTest.show);

    return (
        <AppLayout breadcrumbs={[{ title: 'Dashboard', href: dashboard() }, { title: 'Pre-test', href: preTest() }]}>
            <PreTest {...state} />
        </AppLayout>
    );
}

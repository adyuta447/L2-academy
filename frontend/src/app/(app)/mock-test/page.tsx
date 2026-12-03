import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import MockTests from '@/components/pages/mock-test';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { dashboard, mockTest } from '@/routes';
import type { MockTestData } from '@/types/mock-test';

export const metadata: Metadata = { title: 'Mock test' };

export default async function Page() {
    const data = await apiGet<MockTestData>(api.mockTests.index);

    return (
        <AppLayout breadcrumbs={[{ title: 'Dashboard', href: dashboard() }, { title: 'Mock test', href: mockTest() }]}>
            <MockTests {...data} />
        </AppLayout>
    );
}

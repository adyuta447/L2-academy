import type { Metadata } from 'next';
import { cache } from 'react';
import AppLayout from '@/layouts/app-layout';
import MockTestShow from '@/components/pages/mock-test-show';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { dashboard, mockTest, mockTestShow } from '@/routes';
import type { MockTest } from '@/types/mock-test';

const getTest = cache((id: string) => apiGet<MockTest>(api.mockTests.show(id)));

export async function generateMetadata({ params }: PageProps<'/mock-test/[id]'>): Promise<Metadata> {
    const { title } = await getTest((await params).id);

    return { title };
}

export default async function Page({ params }: PageProps<'/mock-test/[id]'>) {
    const test = await getTest((await params).id);

    return (
        <AppLayout
            breadcrumbs={[
                { title: 'Dashboard', href: dashboard() },
                { title: 'Mock test', href: mockTest() },
                { title: test.title, href: mockTestShow(test.id) },
            ]}
        >
            <MockTestShow {...test} />
        </AppLayout>
    );
}

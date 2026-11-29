import type { ComponentProps } from 'react';
import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import TryoutHistoryPage from '@/components/pages/tryout/history';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { tryoutHistory, tryoutIndex } from '@/routes';

export const metadata: Metadata = { title: 'Riwayat Try Out' };

export default async function Page() {
    const props = await apiGet<ComponentProps<typeof TryoutHistoryPage>>(api.tryouts.history);

    return (
        <AppLayout breadcrumbs={[{ title: 'Katalog Try Out', href: tryoutIndex() }, { title: 'Riwayat Try Out', href: tryoutHistory() }]}>
            <TryoutHistoryPage {...props} />
        </AppLayout>
    );
}

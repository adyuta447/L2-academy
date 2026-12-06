import type { ComponentProps } from 'react';
import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import TryoutCatalog from '@/components/pages/tryout/index';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { tryoutIndex } from '@/routes';

export const metadata: Metadata = { title: 'Katalog Paket Try Out TOEFL ITP' };

export default async function Page() {
    const props = await apiGet<ComponentProps<typeof TryoutCatalog>>(api.tryouts.index);

    return (
        <AppLayout breadcrumbs={[{ title: 'Try Out', href: tryoutIndex() }]}>
            <TryoutCatalog {...props} />
        </AppLayout>
    );
}

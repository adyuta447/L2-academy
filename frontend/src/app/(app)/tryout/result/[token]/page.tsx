import type { ComponentProps } from 'react';
import AppLayout from '@/layouts/app-layout';
import TryoutResultPage from '@/components/pages/tryout/result';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { tryoutIndex } from '@/routes';

export default async function Page({ params }: PageProps<'/tryout/result/[token]'>) {
    const { token } = await params;
    const props = await apiGet<ComponentProps<typeof TryoutResultPage>>(api.results(token));

    return (
        <AppLayout breadcrumbs={[{ title: 'Katalog Try Out', href: tryoutIndex() }, { title: 'Hasil & Skor IRT', href: '#' }]}>
            <TryoutResultPage {...props} />
        </AppLayout>
    );
}

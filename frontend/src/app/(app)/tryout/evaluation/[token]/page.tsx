import type { ComponentProps } from 'react';
import AppLayout from '@/layouts/app-layout';
import TryoutEvaluationPage from '@/components/pages/tryout/evaluation';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { tryoutIndex } from '@/routes';

export default async function Page({ params }: PageProps<'/tryout/evaluation/[token]'>) {
    const { token } = await params;
    const props = await apiGet<ComponentProps<typeof TryoutEvaluationPage>>(api.evaluations(token));

    return (
        <AppLayout breadcrumbs={[{ title: 'Paket Try Out', href: tryoutIndex() }, { title: 'Pembahasan Soal', href: '#' }]}>
            <TryoutEvaluationPage {...props} />
        </AppLayout>
    );
}

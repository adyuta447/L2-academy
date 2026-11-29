import type { ComponentProps } from 'react';
import AppLayout from '@/layouts/app-layout';
import TryoutShow from '@/components/pages/tryout/show';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { tryoutIndex } from '@/routes';

export default async function Page({ params }: PageProps<'/tryout/[code]'>) {
    const { code } = await params;
    const props = await apiGet<ComponentProps<typeof TryoutShow>>(api.tryouts.show(code));

    return (
        <AppLayout breadcrumbs={[{ title: 'Katalog Try Out', href: tryoutIndex() }]}>
            <TryoutShow {...props} />
        </AppLayout>
    );
}

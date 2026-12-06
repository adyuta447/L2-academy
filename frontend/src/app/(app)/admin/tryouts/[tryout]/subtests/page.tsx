import type { ComponentProps } from 'react';
import AdminSubtestsPage from '@/components/pages/admin/subtests/index';
import AppLayout from '@/layouts/app-layout';
import { adminTryoutsIndex } from '@/routes';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';

export default async function Page({ params }: PageProps<'/admin/tryouts/[tryout]/subtests'>) {
    const { tryout } = await params;
    const props = await apiGet<ComponentProps<typeof AdminSubtestsPage>>(api.admin.subtests(tryout));

    return (
        <AppLayout breadcrumbs={[{ title: 'Kelola Try Out', href: adminTryoutsIndex() }, { title: 'Bagian Tes', href: '#' }]}>
            <AdminSubtestsPage {...props} />
        </AppLayout>
    );
}

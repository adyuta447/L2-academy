import type { ComponentProps } from 'react';
import AdminTryoutForm from '@/components/pages/admin/tryouts/form';
import AppLayout from '@/layouts/app-layout';
import { adminTryoutsIndex } from '@/routes';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';

export default async function Page({ params }: PageProps<'/admin/tryouts/[tryout]/edit'>) {
    const { tryout } = await params;
    const props = await apiGet<ComponentProps<typeof AdminTryoutForm>>(api.admin.tryout(tryout));

    return (
        <AppLayout breadcrumbs={[{ title: 'Kelola Try Out', href: adminTryoutsIndex() }, { title: 'Edit Paket', href: '#' }]}>
            <AdminTryoutForm {...props} mode="edit" />
        </AppLayout>
    );
}

import type { ComponentProps } from 'react';
import type { Metadata } from 'next';
import AdminTryoutsIndex from '@/components/pages/admin/tryouts/index';
import AppLayout from '@/layouts/app-layout';
import { adminTryoutsIndex } from '@/routes';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';

export const metadata: Metadata = { title: 'Kelola Paket Try Out • Admin' };

export default async function Page() {
    const props = await apiGet<ComponentProps<typeof AdminTryoutsIndex>>(api.admin.tryouts);

    return (
        <AppLayout breadcrumbs={[{ title: 'Kelola Try Out', href: adminTryoutsIndex() }]}>
            <AdminTryoutsIndex {...props} />
        </AppLayout>
    );
}

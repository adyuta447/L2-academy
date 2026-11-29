import type { ComponentProps } from 'react';
import AdminTryoutForm from '@/components/pages/admin/tryouts/form';
import AppLayout from '@/layouts/app-layout';
import { adminTryoutsCreate, adminTryoutsIndex } from '@/routes';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';

export default async function Page() {
    const props = await apiGet<ComponentProps<typeof AdminTryoutForm>>(api.admin.defaults);

    return (
        <AppLayout breadcrumbs={[{ title: 'Kelola Try Out', href: adminTryoutsIndex() }, { title: 'Buat Paket', href: adminTryoutsCreate() }]}>
            <AdminTryoutForm {...props} mode="create" tryout={null} />
        </AppLayout>
    );
}

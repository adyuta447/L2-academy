import type { ComponentProps } from 'react';
import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import ProfilePage from '@/components/pages/profile';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { dashboard, profileEdit } from '@/routes';

export const metadata: Metadata = { title: 'Profil & Target PTN' };

export default async function Page() {
    const props = await apiGet<ComponentProps<typeof ProfilePage>>(api.profile.show);

    return (
        <AppLayout breadcrumbs={[{ title: 'Beranda', href: dashboard() }, { title: 'Profil & Target PTN', href: profileEdit() }]}>
            <ProfilePage {...props} />
        </AppLayout>
    );
}

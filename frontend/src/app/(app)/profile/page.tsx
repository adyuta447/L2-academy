import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import ProfilePage from '@/components/pages/profile';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { dashboard, profileEdit } from '@/routes';
import type { ProfileData } from '@/types/profile';

export const metadata: Metadata = { title: 'Profile' };

export default async function Page() {
    const props = await apiGet<Partial<ProfileData>>(api.profile.show);

    return (
        <AppLayout breadcrumbs={[{ title: 'Dashboard', href: dashboard() }, { title: 'Profile', href: profileEdit() }]}>
            <ProfilePage {...props} />
        </AppLayout>
    );
}

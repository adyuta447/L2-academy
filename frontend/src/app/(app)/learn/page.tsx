import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import Learn from '@/components/pages/learn';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { getAuth } from '@/lib/auth';
import { can } from '@/lib/permissions';
import { dashboard, learn } from '@/routes';
import type { LearnData } from '@/types/learn';
import type { ProfileData } from '@/types/profile';

export const metadata: Metadata = { title: 'Learn' };

export default async function Page({ searchParams }: PageProps<'/learn'>) {
    const { level } = await searchParams;
    const [data, { access }, { user }] = await Promise.all([
        apiGet<LearnData>(api.learn.index(typeof level === 'string' ? level : undefined)),
        apiGet<ProfileData>(api.profile.show),
        getAuth(),
    ]);

    return (
        <AppLayout breadcrumbs={[{ title: 'Dashboard', href: dashboard() }, { title: 'Learn', href: learn() }]}>
            <Learn {...data} access={can(user, 'manage-content') || !!access?.coverage.materials} />
        </AppLayout>
    );
}

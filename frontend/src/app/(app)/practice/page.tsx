import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import Practice from '@/components/pages/practice';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { getAuth } from '@/lib/auth';
import { can } from '@/lib/permissions';
import { dashboard, practice } from '@/routes';
import type { PracticeSetSummary } from '@/types/practice';
import type { ProfileData } from '@/types/profile';

export const metadata: Metadata = { title: 'Practice' };

export default async function Page() {
    const [{ sets }, { access, level }, { user }] = await Promise.all([apiGet<{ sets: PracticeSetSummary[] }>(api.practice.index), apiGet<ProfileData>(api.profile.show), getAuth()]);

    return (
        <AppLayout breadcrumbs={[{ title: 'Dashboard', href: dashboard() }, { title: 'Practice', href: practice() }]}>
            <Practice sets={sets} placement={level} access={can(user, 'manage-content') || !!access?.coverage.practice} />
        </AppLayout>
    );
}

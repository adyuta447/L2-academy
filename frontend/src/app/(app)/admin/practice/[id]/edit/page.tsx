import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import { PracticeSetForm } from '@/components/organisms/practice-set-form';
import { PublishedPracticeSet } from '@/components/organisms/published-practice-set';
import { AdminEditor } from '@/components/templates/admin-editor';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { adminCategories } from '@/lib/practice/categories';
import { adminPractice, adminPracticeEdit, dashboard } from '@/routes';
import type { AdminPracticeSetData } from '@/types/admin';

export const metadata: Metadata = { title: 'Edit practice set, Admin' };

export default async function Page({ params }: PageProps<'/admin/practice/[id]/edit'>) {
    const data = await apiGet<AdminPracticeSetData>(api.admin.practiceSet((await params).id));
    const { set } = data;

    return (
        <AppLayout breadcrumbs={[{ title: 'Dashboard', href: dashboard() }, { title: 'Practice sets', href: adminPractice() }, { title: set.title, href: adminPracticeEdit(set.id) }]}>
            <AdminEditor back={{ href: adminPractice(), label: 'Back to practice sets' }} title={set.published_at ? 'Published set.' : 'Edit draft.'} lead={`${adminCategories[set.skill].label}. ${set.published_at ? 'Learners see this content as it is.' : 'Learners do not see a draft until you publish it.'}`}>
                {set.published_at ? <PublishedPracticeSet {...data} /> : <PracticeSetForm data={data} />}
            </AdminEditor>
        </AppLayout>
    );
}

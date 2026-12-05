import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import { PracticeSetForm } from '@/components/organisms/practice-set-form';
import { AdminEditor } from '@/components/templates/admin-editor';
import { adminCategories } from '@/lib/practice/categories';
import { adminPractice, adminPracticeCreate, dashboard } from '@/routes';
import type { PracticeSkill } from '@/types/admin';

export const metadata: Metadata = { title: 'Add practice set, Admin' };

export default async function Page({ searchParams }: PageProps<'/admin/practice/create'>) {
    const { skill } = await searchParams;
    const initial = typeof skill === 'string' && Object.hasOwn(adminCategories, skill) ? (skill as PracticeSkill) : undefined;

    return (
        <AppLayout breadcrumbs={[{ title: 'Dashboard', href: dashboard() }, { title: 'Practice sets', href: adminPractice() }, { title: 'Add practice set', href: adminPracticeCreate() }]}>
            <AdminEditor back={{ href: adminPractice(), label: 'Back to practice sets' }} title="Add a practice set." lead="Pick the part of the test, add the text or audio, then write the questions with their answers. It stays a draft until you publish it.">
                <PracticeSetForm data={null} skill={initial} />
            </AdminEditor>
        </AppLayout>
    );
}

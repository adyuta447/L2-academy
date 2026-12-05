import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import { LessonForm } from '@/components/organisms/lesson-form';
import { AdminEditor } from '@/components/templates/admin-editor';
import { blankLesson } from '@/lib/admin/content';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { levels } from '@/lib/landing/content';
import { adminMaterials, adminMaterialsCreate, dashboard } from '@/routes';
import type { AdminMaterial } from '@/types/admin';

export const metadata: Metadata = { title: 'Add lesson, Admin' };

export default async function Page({ searchParams }: PageProps<'/admin/materials/create'>) {
    const { level } = await searchParams;
    const { materials } = await apiGet<{ materials: AdminMaterial[] }>(api.admin.materials);
    const lesson = blankLesson(levels.find((item) => item === level));

    return (
        <AppLayout breadcrumbs={[{ title: 'Dashboard', href: dashboard() }, { title: 'Lessons', href: adminMaterials() }, { title: 'Add lesson', href: adminMaterialsCreate() }]}>
            <AdminEditor back={{ href: adminMaterials(lesson.level), label: 'Back to lessons' }} title="Add a lesson." lead="Fill in the details, add the video, then write the three quiz questions. You can save a draft and finish later.">
                <LessonForm lesson={lesson} taken={materials} />
            </AdminEditor>
        </AppLayout>
    );
}

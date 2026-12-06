import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import { LessonForm } from '@/components/organisms/lesson-form';
import { AdminEditor } from '@/components/templates/admin-editor';
import { toLesson } from '@/lib/admin/materials';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { skills } from '@/lib/learn/skills';
import { adminMaterials, adminMaterialsEdit, dashboard } from '@/routes';
import type { AdminMaterial, AdminMaterialQuestion } from '@/types/admin';

export const metadata: Metadata = { title: 'Edit lesson, Admin' };

export default async function Page({ params }: PageProps<'/admin/materials/[id]/edit'>) {
    const { material, questions } = await apiGet<{ material: AdminMaterial; questions: AdminMaterialQuestion[] }>(api.admin.material((await params).id));
    const lesson = toLesson(material, questions);

    return (
        <AppLayout breadcrumbs={[{ title: 'Dashboard', href: dashboard() }, { title: 'Lessons', href: adminMaterials(lesson.level) }, { title: lesson.title, href: adminMaterialsEdit(lesson.id!) }]}>
            <AdminEditor back={{ href: adminMaterials(lesson.level), label: 'Back to lessons' }} title="Edit lesson." lead={`${lesson.level} ${skills[lesson.skill].label}, lesson ${lesson.position}. Changes show up for learners as soon as you save a published lesson.`}>
                <LessonForm lesson={lesson} />
            </AdminEditor>
        </AppLayout>
    );
}

import type { Metadata } from 'next';
import { cache } from 'react';
import AppLayout from '@/layouts/app-layout';
import Lesson from '@/components/pages/lesson';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { dashboard, learn, learnMaterial } from '@/routes';
import type { Lesson as LessonData, LessonQuizQuestion } from '@/types/learn';

const getLesson = cache((id: string) => apiGet<LessonData>(api.learn.show(id)));

export async function generateMetadata({ params }: PageProps<'/learn/[id]'>): Promise<Metadata> {
    const { title } = await getLesson((await params).id);

    return { title };
}

export default async function Page({ params }: PageProps<'/learn/[id]'>) {
    const lesson = await getLesson((await params).id);

    const quiz = lesson.quiz.unlocked ? await apiGet<{ questions: LessonQuizQuestion[] }>(api.learn.quiz(lesson.id)) : null;

    return (
        <AppLayout
            breadcrumbs={[
                { title: 'Dashboard', href: dashboard() },
                { title: 'Learn', href: learn(lesson.level) },
                { title: lesson.title, href: learnMaterial(lesson.id) },
            ]}
        >
            <Lesson lesson={lesson} questions={quiz?.questions} />
        </AppLayout>
    );
}

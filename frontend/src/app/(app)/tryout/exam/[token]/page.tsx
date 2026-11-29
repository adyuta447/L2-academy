import type { ComponentProps } from 'react';
import TryoutExam from '@/components/pages/tryout/exam';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';

export default async function Page({ params }: PageProps<'/tryout/exam/[token]'>) {
    const { token } = await params;
    const props = await apiGet<ComponentProps<typeof TryoutExam>>(api.exams.show(token));

    return (
        <TryoutExam {...props} />
    );
}

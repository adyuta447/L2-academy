import type { ComponentProps } from 'react';
import AdminQuestionsPage from '@/components/pages/admin/questions/index';
import AppLayout from '@/layouts/app-layout';
import { adminTryoutsIndex } from '@/routes';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';

export default async function Page({ params }: PageProps<'/admin/tryouts/[tryout]/subtests/[subtest]/questions'>) {
    const { tryout, subtest } = await params;
    const [props, { stimuli }] = await Promise.all([
        apiGet<ComponentProps<typeof AdminQuestionsPage>>(api.admin.questions(tryout, subtest)),
        apiGet<Pick<ComponentProps<typeof AdminQuestionsPage>, 'stimuli'>>(api.admin.stimuli(tryout, subtest)),
    ]);

    return (
        <AppLayout breadcrumbs={[{ title: 'Kelola Try Out', href: adminTryoutsIndex() }, { title: 'Bank Soal', href: '#' }]}>
            <AdminQuestionsPage {...props} stimuli={stimuli} />
        </AppLayout>
    );
}

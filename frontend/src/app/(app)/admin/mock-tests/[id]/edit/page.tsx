import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import { MockTestForm } from '@/components/organisms/mock-test-form';
import { AdminEditor } from '@/components/templates/admin-editor';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { adminMockTests, adminMockTestsEdit, dashboard } from '@/routes';
import type { AdminMockTest } from '@/types/admin';

export const metadata: Metadata = { title: 'Edit mock test, Admin' };

export default async function Page({ params }: PageProps<'/admin/mock-tests/[id]/edit'>) {
    const test = await apiGet<AdminMockTest>(api.admin.mockTest((await params).id));

    return (
        <AppLayout breadcrumbs={[{ title: 'Dashboard', href: dashboard() }, { title: 'Mock tests', href: adminMockTests() }, { title: test.title, href: adminMockTestsEdit(test.id!) }]}>
            <AdminEditor back={{ href: adminMockTests(), label: 'Back to mock tests' }} title="Edit mock test." lead="Changes show up for learners as soon as you save a published mock test.">
                <MockTestForm test={test} />
            </AdminEditor>
        </AppLayout>
    );
}

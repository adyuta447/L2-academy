import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import { MockTestForm } from '@/components/organisms/mock-test-form';
import { AdminEditor } from '@/components/templates/admin-editor';
import { blankMockTest } from '@/lib/admin/content';
import { adminMockTests, adminMockTestsCreate, dashboard } from '@/routes';

export const metadata: Metadata = { title: 'Add mock test, Admin' };

export default function Page() {
    return (
        <AppLayout breadcrumbs={[{ title: 'Dashboard', href: dashboard() }, { title: 'Mock tests', href: adminMockTests() }, { title: 'Add mock test', href: adminMockTestsCreate() }]}>
            <AdminEditor back={{ href: adminMockTests(), label: 'Back to mock tests' }} title="Add a mock test." lead="Set the time limit for each section, then write its questions. Listening questions need an audio link.">
                <MockTestForm test={blankMockTest()} />
            </AdminEditor>
        </AppLayout>
    );
}

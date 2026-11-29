import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import Appearance from '@/components/pages/settings/appearance';
import SettingsLayout from '@/layouts/settings/layout';
import { editAppearance } from '@/routes';

export const metadata: Metadata = { title: 'Appearance settings' };

export default function Page() {

    return (
        <AppLayout breadcrumbs={[{ title: 'Appearance settings', href: editAppearance() }]}>
            <SettingsLayout><Appearance /></SettingsLayout>
        </AppLayout>
    );
}

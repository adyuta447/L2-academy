import type { ComponentProps } from 'react';
import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import Security from '@/components/pages/settings/security';
import SettingsLayout from '@/layouts/settings/layout';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { editSecurity } from '@/routes';

export const metadata: Metadata = { title: 'Security settings' };

export default async function Page() {
    const props = await apiGet<ComponentProps<typeof Security>>(api.settings.security);

    return (
        <AppLayout breadcrumbs={[{ title: 'Security settings', href: editSecurity() }]}>
            <SettingsLayout><Security {...props} /></SettingsLayout>
        </AppLayout>
    );
}

import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import AdminContent from '@/components/pages/admin-content';
import { materialLevelList } from '@/lib/admin/materials';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { adminMaterials, dashboard } from '@/routes';
import type { AdminMaterial } from '@/types/admin';

export const metadata: Metadata = { title: 'Lessons, Admin' };

export default async function Page({ searchParams }: PageProps<'/admin/materials'>) {
    const { level } = await searchParams;
    const { materials } = await apiGet<{ materials: AdminMaterial[] }>(api.admin.materials);

    return (
        <AppLayout breadcrumbs={[{ title: 'Dashboard', href: dashboard() }, { title: 'Lessons', href: adminMaterials() }]}>
            <AdminContent kind="lessons" {...materialLevelList(materials, level)} />
        </AppLayout>
    );
}

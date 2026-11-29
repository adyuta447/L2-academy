import { cookies } from 'next/headers';
import AppLayoutTemplate from '@/layouts/app/app-sidebar-layout';
import type { BreadcrumbItem } from '@/types';

export default async function AppLayout({
    breadcrumbs = [],
    children,
}: {
    breadcrumbs?: BreadcrumbItem[];
    children: React.ReactNode;
}) {
    const sidebarState = (await cookies()).get('sidebar_state')?.value;

    return (
        <AppLayoutTemplate breadcrumbs={breadcrumbs} sidebarOpen={sidebarState !== 'false'}>
            {children}
        </AppLayoutTemplate>
    );
}

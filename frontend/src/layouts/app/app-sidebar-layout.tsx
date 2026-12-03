import { AppContent } from '@/components/app-content';
import { AppShell } from '@/components/app-shell';
import { AppSidebar } from '@/components/app-sidebar';
import { AppSidebarHeader } from '@/components/app-sidebar-header';
import { BottomNav } from '@/components/organisms/bottom-nav';
import type { AppLayoutProps } from '@/types';

export default function AppSidebarLayout({
    children,
    breadcrumbs = [],
    sidebarOpen,
}: AppLayoutProps) {
    return (
        <AppShell variant="sidebar" sidebarOpen={sidebarOpen}>
            <AppSidebar />
            <AppContent variant="sidebar" className="min-w-0 overflow-x-clip max-md:pb-[calc(4.75rem+env(safe-area-inset-bottom))]">
                <AppSidebarHeader breadcrumbs={breadcrumbs} />
                {children}
            </AppContent>
            <BottomNav />
        </AppShell>
    );
}

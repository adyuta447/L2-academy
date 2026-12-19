'use client';

import Link from 'next/link';
import AppLogoIcon from '@/components/app-logo-icon';
import { book, bubble, chart, learner, monitor22x15, pencil } from '@/components/atoms/pixel-art';
import { Wordmark } from '@/components/atoms/wordmark';
import { SideNavGroup } from '@/components/molecules/side-nav-group';
import type { SideNavEntry } from '@/components/molecules/side-nav-item';
import { NavUser } from '@/components/nav-user';
import { Sidebar, SidebarContent, SidebarFooter, SidebarHeader } from '@/components/ui/sidebar';
import { useAuth } from '@/hooks/use-auth';
import { can } from '@/lib/permissions';
import { adminMaterials, adminPractice, adminTryoutsIndex, blog, dashboard, learn, practice, profileEdit, tryoutIndex } from '@/routes';
import '@/styles/landing.css';

export const learnerNav: SideNavEntry[] = [
    { title: 'Dashboard', href: dashboard(), sprite: chart },
    { title: 'Learn', href: learn(), sprite: book },
    { title: 'Practice', href: practice(), sprite: pencil },
    { title: 'Mock test', href: tryoutIndex(), sprite: monitor22x15 },
    { title: 'Blog', href: blog(), sprite: bubble },
    { title: 'Profile', href: profileEdit(), sprite: learner },
];

const adminNav: SideNavEntry[] = [
    { title: 'Lessons', href: adminMaterials(), sprite: book },
    { title: 'Practice sets', href: adminPractice(), sprite: pencil },
    { title: 'Mock tests', href: adminTryoutsIndex(), sprite: monitor22x15 },
];

export function AppSidebar() {
    const { user } = useAuth();

    return (
        <Sidebar collapsible="icon" className="border-r-2 border-l2-indigo/10">
            <div className="l2 l2-sidebar flex h-full flex-col bg-l2-alice">
                <SidebarHeader className="h-[72px] shrink-0 justify-center border-b-2 border-[var(--line)] px-5 group-data-[collapsible=icon]:items-center group-data-[collapsible=icon]:px-0">
                    <Link prefetch href={dashboard()} className="l2-logo w-fit" aria-label="L2 Academy dashboard">
                        <span className="group-data-[collapsible=icon]:hidden [&_img]:h-10">
                            <Wordmark />
                        </span>
                        <AppLogoIcon className="hidden size-9 group-data-[collapsible=icon]:block" />
                    </Link>
                </SidebarHeader>

                <SidebarContent className="gap-6 py-5">
                    <SideNavGroup label="Learn" items={learnerNav} />
                    {can(user, 'manage-content') && <SideNavGroup label="Admin" items={adminNav} showLabel />}
                </SidebarContent>

                <SidebarFooter className="border-t-2 border-[var(--line)] p-3 group-data-[collapsible=icon]:items-center">
                    <NavUser />
                </SidebarFooter>
            </div>
        </Sidebar>
    );
}

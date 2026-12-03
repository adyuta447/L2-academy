'use client';

import { PanelLeft } from 'lucide-react';
import Link from 'next/link';
import { Cta } from '@/components/atoms/cta';
import { Wordmark } from '@/components/atoms/wordmark';
import { Breadcrumbs } from '@/components/breadcrumbs';
import { NotificationMenu } from '@/components/organisms/notification-menu';
import { useSidebar } from '@/components/ui/sidebar';
import { dashboard, home } from '@/routes';
import type { BreadcrumbItem as BreadcrumbItemType } from '@/types';

export function AppSidebarHeader({ breadcrumbs = [] }: { breadcrumbs?: BreadcrumbItemType[] }) {
    const { toggleSidebar } = useSidebar();

    return (
        <header className="l2 flex h-[72px] bg-l2-alice shrink-0 items-center gap-4 border-b-2 border-[var(--line)] px-4 md:px-6">
            <button type="button" onClick={toggleSidebar} aria-label="Toggle sidebar" className="l2-btn l2-btn--ghost l2-btn--sm notch size-10 px-0! max-md:hidden">
                <PanelLeft className="size-4" aria-hidden="true" />
            </button>
            <Link prefetch href={dashboard()} aria-label="L2 Academy dashboard" className="l2-logo w-fit md:hidden [&_img]:h-10">
                <Wordmark />
            </Link>
            <div className="l2-pixel min-w-0 flex-1 text-l2-muted max-md:hidden [&_a]:hover:text-l2-royal [&_li]:text-[0.75rem]">
                <Breadcrumbs breadcrumbs={breadcrumbs} />
            </div>
            <Cta href={home()} variant="ghost" size="sm" className="max-md:hidden">
                Back to site
            </Cta>
            <NotificationMenu className="ml-auto md:ml-0" />
        </header>
    );
}

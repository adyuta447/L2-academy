/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import Link from 'next/link';
import type { DashboardAction } from '@/types/dashboard';

interface PanelHeadingProps {
    title: string;
    text?: string;
    action?: DashboardAction;
    id?: string;
}

export function PanelHeading({ title, text, action, id }: PanelHeadingProps) {
    return (
        <div className="flex flex-wrap items-end justify-between gap-x-6 gap-y-2">
            <div>
                <h2 id={id} className="l2-title text-[length:var(--t-m)] font-extrabold">
                    {title}
                </h2>
                {text && <p className="mt-1 text-[0.9375rem] text-l2-muted">{text}</p>}
            </div>
            {action && (
                <Link prefetch href={action.href} className="l2-link text-[0.9375rem] font-semibold">
                    {action.label}
                </Link>
            )}
        </div>
    );
}

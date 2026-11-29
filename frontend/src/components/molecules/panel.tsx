/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { ReactNode } from 'react';
import { cn } from '@/lib/utils';

interface PanelProps {
    id: string;
    title: string;
    description?: string;
    tone?: 'default' | 'danger';
    className?: string;
    children: ReactNode;
}

export function Panel({ id, title, description, tone = 'default', className, children }: PanelProps) {
    return (
        <section
            aria-labelledby={id}
            className={cn(
                'notch-2 bg-white p-5 sm:p-8',
                tone === 'danger' ? 'shadow-[inset_0_0_0_2px_var(--red),0_var(--px)_0_0_var(--red)]' : 'px-outline',
                className,
            )}
        >
            <h2 id={id} className="l2-title text-[length:var(--t-m)] font-extrabold">
                {title}
            </h2>
            {description && <p className="mt-1 max-w-[40rem] text-[0.9375rem] text-l2-muted">{description}</p>}
            <div className="mt-6">{children}</div>
        </section>
    );
}

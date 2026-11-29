/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import Link from 'next/link';
import { ProgressBar } from '@/components/atoms/progress-bar';

interface ProgressItemProps {
    label: string;
    done: number;
    total: number;
    href: string;
}

export function ProgressItem({ label, done, total, href }: ProgressItemProps) {
    const left = Math.max(0, total - done);

    return (
        <li>
            <div className="flex items-baseline justify-between gap-3">
                <Link prefetch href={href} className="l2-link font-semibold">
                    {label}
                </Link>
                <span className="l2-pixel text-l2-muted">{left === 0 ? 'All done' : `${left} to go`}</span>
            </div>
            <ProgressBar value={total > 0 ? done / total : 0} className="mt-2" />
        </li>
    );
}

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import Link from 'next/link';
import { Pixel } from '@/components/atoms/pixel';
import { check, lock } from '@/components/atoms/pixel-art';
import type { Sprite } from '@/components/atoms/pixel-art';
import { SpriteTile } from '@/components/atoms/sprite-tile';
import { StatusTag } from '@/components/atoms/status-tag';
import { cn } from '@/lib/utils';
import type { LessonStatus } from '@/types/learn';

export type ActivityStatus = LessonStatus | 'published' | 'draft' | 'hidden';

interface ActivityCardProps {
    title: string;
    meta: string;
    status: ActivityStatus;
    href: string;
    sprite: Sprite;
}

export interface ActivityItem extends Omit<ActivityCardProps, 'sprite'> {
    id: number;
    skill: string;
}

function Status({ status }: Pick<ActivityCardProps, 'status'>) {
    if (status === 'done') {
        return (
            <StatusTag tone="turquoise">
                <Pixel sprite={check} style={{ width: 12, height: 12 }} />
                Done
            </StatusTag>
        );
    }
    if (status === 'locked') {
        return (
            <span className="l2-pixel flex items-center gap-1.5 text-l2-muted">
                <Pixel sprite={lock} style={{ width: 14, height: 14 }} />
                Locked
            </span>
        );
    }

    const tags = { current: ['royal', 'Up next'], open: ['alice', 'Open'], published: ['turquoise', 'Published'], draft: ['alice', 'Draft'], hidden: ['alice', 'Hidden'] } as const;
    const [tone, text] = tags[status];

    return <StatusTag tone={tone}>{text}</StatusTag>;
}

export function ActivityCard({ title, meta, status, href, sprite }: ActivityCardProps) {
    const locked = status === 'locked';
    const body = (
        <>
            <SpriteTile sprite={sprite} size="sm" className={cn('sm:size-9 sm:p-1.5', locked && 'opacity-50')} />
            <div className="min-w-0 flex-1">
                <h3 className={cn('l2-title text-base font-extrabold sm:text-[1.0625rem]', locked && 'text-l2-muted')}>{title}</h3>
                <p className="mt-0.5 text-[0.8125rem] text-l2-muted">{meta}</p>
            </div>
            <div className="shrink-0">
                <Status status={status} />
            </div>
        </>
    );
    const base = 'notch-2 flex items-center gap-3 px-3 py-3 sm:gap-4 sm:px-4';

    if (locked) {
        return (
            <div aria-disabled="true" className={cn(base, 'bg-l2-alice/50 shadow-[inset_0_0_0_2px_var(--line)]')}>
                {body}
            </div>
        );
    }

    return (
        <Link prefetch={false} href={href} className={cn(base, 'px-outline l2-lift bg-white', status === 'current' && 'bg-l2-alice')}>
            {body}
        </Link>
    );
}

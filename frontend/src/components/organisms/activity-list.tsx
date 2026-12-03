/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { useId, useState } from 'react';
import { Notice } from '@/components/atoms/notice';
import { ActivityCard } from '@/components/molecules/activity-card';
import type { ActivityItem } from '@/components/molecules/activity-card';
import { FilterChips } from '@/components/molecules/filter-chips';
import { skills } from '@/lib/learn/skills';
import type { Skill } from '@/types/dashboard';

type Filter = Skill | 'all';

const options: { value: Filter; label: string }[] = [
    { value: 'all', label: 'All skills' },
    ...(Object.keys(skills) as Skill[]).map((skill) => ({ value: skill, label: skills[skill].label })),
];

interface ActivityListProps {
    title: string;
    noun: string;
    items: ActivityItem[];
}

export function ActivityList({ title, noun, items }: ActivityListProps) {
    const titleId = useId();
    const [filter, setFilter] = useState<Filter>('all');
    const shown = filter === 'all' ? items : items.filter((item) => item.skill === filter);

    return (
        <section aria-labelledby={titleId}>
            <div className="flex flex-wrap items-center justify-between gap-3">
                <h2 id={titleId} className="l2-title text-[1.25rem] font-extrabold">
                    {title}
                </h2>
                <FilterChips label="Filter by skill" options={options} value={filter} onChange={setFilter} />
            </div>
            {shown.length > 0 ? (
                <ol className="mt-3 grid gap-2">
                    {shown.map(({ id, skill, ...item }) => (
                        <li key={id}>
                            <ActivityCard {...item} sprite={skills[skill].sprite} />
                        </li>
                    ))}
                </ol>
            ) : (
                <Notice className="mt-3 text-l2-muted">
                    No {filter} {noun} at this level yet.
                </Notice>
            )}
        </section>
    );
}

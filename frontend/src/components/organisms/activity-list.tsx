/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { useId, useState } from 'react';
import { Notice } from '@/components/atoms/notice';
import { ActivityCard } from '@/components/molecules/activity-card';
import type { ActivityItem } from '@/components/molecules/activity-card';
import { FilterChips } from '@/components/molecules/filter-chips';
import { skills } from '@/lib/learn/skills';
import type { Group } from '@/lib/practice/categories';

interface ActivityListProps {
    title: string;
    noun: string;
    items: ActivityItem[];
    groups?: Record<string, Group>;
    allLabel?: string;
}

export function ActivityList({ title, noun, items, groups = skills, allLabel = 'All skills' }: ActivityListProps) {
    const titleId = useId();
    const [filter, setFilter] = useState('all');
    const options = [{ value: 'all', label: allLabel }, ...Object.entries(groups).map(([value, group]) => ({ value, label: group.label }))];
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
                            <ActivityCard {...item} sprite={groups[skill].sprite} />
                        </li>
                    ))}
                </ol>
            ) : (
                <Notice className="mt-3 text-l2-muted">
                    No {groups[filter]?.label} {noun} here yet.
                </Notice>
            )}
        </section>
    );
}

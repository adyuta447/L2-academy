/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { useState } from 'react';
import { FilterChips } from '@/components/molecules/filter-chips';
import { LessonCard } from '@/components/molecules/lesson-card';
import { skills } from '@/lib/learn/skills';
import type { Skill } from '@/types/dashboard';
import type { LessonSummary } from '@/types/learn';

type Filter = Skill | 'all';

const options: { value: Filter; label: string }[] = [
    { value: 'all', label: 'All skills' },
    ...(Object.keys(skills) as Skill[]).map((skill) => ({ value: skill, label: skills[skill].label })),
];

export function LessonList({ lessons }: { lessons: LessonSummary[] }) {
    const [filter, setFilter] = useState<Filter>('all');
    const numbered = lessons.map((lesson, index) => ({ lesson, number: index + 1 }));
    const shown = filter === 'all' ? numbered : numbered.filter(({ lesson }) => lesson.skill === filter);

    return (
        <section aria-labelledby="lessons-title">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <h2 id="lessons-title" className="l2-title text-[1.25rem] font-extrabold">
                    Lessons
                </h2>
                <FilterChips label="Filter by skill" options={options} value={filter} onChange={setFilter} />
            </div>
            {shown.length > 0 ? (
                <ol className="mt-3 grid gap-2">
                    {shown.map(({ lesson, number }) => (
                        <li key={lesson.id}>
                            <LessonCard lesson={lesson} number={number} />
                        </li>
                    ))}
                </ol>
            ) : (
                <p className="notch-2 mt-3 bg-l2-alice p-4 text-l2-muted">No {filter} lessons at this level yet.</p>
            )}
        </section>
    );
}

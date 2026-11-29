'use client';

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { useState } from 'react';
import type { KeyboardEvent } from 'react';
import { mockOptions } from '@/lib/landing/mock-options';

interface UseMockTestProps {
    sections: { answer: number; options?: string[]; parts?: string[] }[];
    idPrefix: string;
}

export function useMockTest({ sections, idPrefix }: UseMockTestProps) {
    const [active, setActive] = useState(0);
    const [picks, setPicks] = useState<(number | null)[]>(() => sections.map(() => null));
    const [switched, setSwitched] = useState(false);

    const section = sections[active];
    const picked = picks[active];

    const select = (index: number) => {
        setActive(index);
        setSwitched(true);
    };

    const onTabKey = (event: KeyboardEvent<HTMLButtonElement>) => {
        const last = sections.length - 1;
        const next = { ArrowRight: active === last ? 0 : active + 1, ArrowLeft: active === 0 ? last : active - 1, Home: 0, End: last }[event.key];

        if (next === undefined) {
            return;
        }

        event.preventDefault();
        select(next);
        document.getElementById(`${idPrefix}-tab-${next}`)?.focus();
    };

    return {
        active,
        picked,
        switched,
        options: mockOptions(section),
        isRight: picked === section.answer,
        stateOf: (index: number): 'idle' | 'right' | 'wrong' => {
            if (picked === null) {
                return 'idle';
            }

            return index === section.answer ? 'right' : index === picked ? 'wrong' : 'idle';
        },
        select,
        onTabKey,
        pick: (option: number) => setPicks((current) => current.map((value, i) => (i === active ? option : value))),
    };
}

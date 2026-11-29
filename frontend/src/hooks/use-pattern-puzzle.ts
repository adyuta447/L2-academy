'use client';

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { useState } from 'react';

interface UsePatternPuzzleProps {
    answer: string;
}

export function usePatternPuzzle({ answer }: UsePatternPuzzleProps) {
    const [picked, setPicked] = useState<string | null>(null);

    return {
        picked,
        solved: picked === answer,
        pick: setPicked,
    };
}

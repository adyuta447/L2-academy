'use client';

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { useState } from 'react';

interface UseAccordionProps {
    initial?: number | null;
}

export function useAccordion({ initial = null }: UseAccordionProps = {}) {
    const [openIndex, setOpenIndex] = useState<number | null>(initial);

    return {
        isOpen: (index: number) => openIndex === index,
        toggle: (index: number) => setOpenIndex((current) => (current === index ? null : index)),
    };
}

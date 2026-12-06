import { book, flag, headphones, mic, pencil } from '@/components/atoms/pixel-art';
import type { Sprite } from '@/components/atoms/pixel-art';
import type { PracticeCategory } from '@/types/practice';

export type Group = { label: string; sprite: Sprite };

export const categories: Record<PracticeCategory, Group> = {
    listening: { label: 'Listening', sprite: headphones },
    reading: { label: 'Reading', sprite: book },
    structure: { label: 'Structure', sprite: pencil },
    written_expression: { label: 'Written Expression', sprite: pencil },
    speaking: { label: 'Speaking', sprite: mic },
};

export const adminCategories: Record<PracticeCategory | 'pretest', Group> = { ...categories, pretest: { label: 'Placement test', sprite: flag } };

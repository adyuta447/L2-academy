import { book, headphones, mic, pencil } from '@/components/atoms/pixel-art';
import type { Sprite } from '@/components/atoms/pixel-art';
import type { Skill } from '@/types/dashboard';

export const skills: Record<Skill, { label: string; sprite: Sprite }> = {
    listening: { label: 'Listening', sprite: headphones },
    reading: { label: 'Reading', sprite: book },
    writing: { label: 'Writing', sprite: pencil },
    speaking: { label: 'Speaking', sprite: mic },
};

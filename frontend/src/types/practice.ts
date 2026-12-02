import type { CefrLevel, Skill } from '@/types/dashboard';
import type { Lesson, LessonStatus, LevelSummary, QuizQuestion } from '@/types/learn';

export interface PracticeSetSummary {
    id: number;
    title: string;
    skill: Skill;
    questions: number;
    minutes: number;
    status: LessonStatus;
    best: number | null;
}

export interface PracticeData {
    placement: CefrLevel | null;
    level: CefrLevel;
    levels: LevelSummary[];
    sets: PracticeSetSummary[];
}

export interface PracticeSet extends Pick<Lesson, 'id' | 'title' | 'level' | 'skill' | 'minutes' | 'position' | 'total' | 'intro' | 'audio' | 'sections' | 'next_id'> {
    questions: QuizQuestion[];
    best: number | null;
}

import type { CefrLevel, Skill } from '@/types/dashboard';

export type LessonStatus = 'done' | 'current' | 'open' | 'locked';

export interface LevelSummary {
    level: CefrLevel;
    done: number;
    total: number;
    locked: boolean;
}

export interface LessonSummary {
    id: number;
    title: string;
    skill: Skill;
    minutes: number;
    status: LessonStatus;
}

export interface LearnData {
    placement: CefrLevel | null;
    level: CefrLevel;
    levels: LevelSummary[];
    lessons: LessonSummary[];
}

export interface QuizQuestion {
    id: number;
    prompt: string;
    options: string[];
}

export interface Lesson {
    id: number;
    title: string;
    level: CefrLevel;
    skill: Skill;
    minutes: number;
    position: number;
    total: number;
    intro: string;
    audio: string | null;
    sections: { heading: string; body: string[] }[];
    quiz: QuizQuestion[];
    done: boolean;
    next_id: number | null;
}

export interface QuizResult {
    score: number;
    total: number;
    answers: { question_id: number; correct: number; explanation?: string }[];
}

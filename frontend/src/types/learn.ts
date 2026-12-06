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
    position: number;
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

export interface LessonQuizResult {
    selected: number;
    correct: boolean;
    explanation: string;
}

export interface LessonQuizQuestion extends QuizQuestion {
    result: LessonQuizResult | null;
}

export interface LessonVideoState {
    url: string;
    duration_seconds: number;
    watched_seconds: number;
    completed: boolean;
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
    video: LessonVideoState;
    quiz: { unlocked: boolean; answered: number; total: number };
    done: boolean;
    next_id: number | null;
}

export interface QuizResult {
    score: number;
    total: number;
    answers: { question_id: number; correct: number; explanation?: string }[];
}

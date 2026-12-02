import type { CefrLevel, Skill } from '@/types/dashboard';
import type { Lesson, LessonStatus, QuizQuestion, QuizResult } from '@/types/learn';

export interface MockTestSummary {
    id: number;
    title: string;
    sections: number;
    questions: number;
    minutes: number;
    status: LessonStatus;
    last_score: number | null;
}

export interface MockScore {
    score: number;
    level: CefrLevel;
}

export interface MockTestData {
    access: boolean;
    latest: (MockScore & { best: number }) | null;
    tests: MockTestSummary[];
}

export interface MockQuestion extends QuizQuestion {
    audio: string | null;
    transcript: string | null;
}

export interface MockSection {
    id: number;
    title: string;
    skill: Skill;
    minutes: number;
    directions: string;
    passage: Lesson['sections'][number] | null;
    questions: MockQuestion[];
}

export interface MockTest {
    id: number;
    title: string;
    sections: MockSection[];
    last_score: number | null;
}

export interface MockResult extends MockScore {
    sections: { id: number; correct: number; total: number; scaled: number }[];
    answers: QuizResult['answers'];
}

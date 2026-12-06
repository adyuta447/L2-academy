import type { QuizQuestion } from '@/types/learn';

export type PracticeCategory = 'listening' | 'reading' | 'structure' | 'written_expression' | 'speaking';

export interface PracticeSetSummary {
    id: number;
    skill: PracticeCategory;
    title: string;
    questions_count: number;
    attempted: boolean;
}

export interface PracticeQuestion extends QuizQuestion {
    type: 'mcq' | 'fill_blank';
}

export interface PracticeSet {
    id: number;
    skill: PracticeCategory;
    title: string;
    passage: string | null;
    audio_url: string | null;
    questions: PracticeQuestion[];
}

export interface PracticeResultItem extends PracticeQuestion {
    selected: number | null;
    text: string | null;
    correct: boolean;
    correct_index: number | null;
    accepted: string[];
    explanation: string;
}

export interface PracticeResult {
    score: number;
    total: number;
    transcript: string | null;
    items: PracticeResultItem[];
}

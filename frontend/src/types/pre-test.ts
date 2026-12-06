import type { CefrLevel } from '@/types/dashboard';
import type { PracticeQuestion } from '@/types/practice';

export interface PreTest {
    id: number;
    title: string;
    passage: string | null;
    audio_url: string | null;
    questions: PracticeQuestion[];
}

export interface PreTestState {
    taken: boolean;
    level: CefrLevel | null;
    test: PreTest | null;
}

export interface PreTestResult {
    score: number;
    total: number;
    level: CefrLevel | null;
}

export type Answers = Record<number, number | string>;

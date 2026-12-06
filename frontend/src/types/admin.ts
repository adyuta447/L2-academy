import type { CefrLevel, Skill } from '@/types/dashboard';
import type { LevelSummary } from '@/types/learn';
import type { PracticeCategory } from '@/types/practice';

export type QuestionType = 'choice' | 'blank' | 'prompt';

export interface AdminQuestion {
    type: QuestionType;
    prompt: string;
    options: string[];
    correct: number;
    answers: string[];
    explanation: string;
    audio_url: string;
    transcript: string;
}

export interface AdminItem {
    id: number;
    title: string;
    skill: Skill;
    position?: number;
    detail: string;
    published: boolean;
}

export interface AdminLevelList {
    level: CefrLevel;
    levels: LevelSummary[];
    items: AdminItem[];
}

export interface AdminLesson {
    id: number | null;
    title: string;
    level: CefrLevel;
    skill: Skill;
    position: number;
    minutes: number;
    video_url: string | null;
    intro: string;
    published: boolean;
    quiz: AdminQuestion[];
}

export interface AdminMaterial extends Omit<AdminLesson, 'id' | 'quiz'> {
    id: number;
}

export interface AdminMaterialQuestion {
    prompt: string;
    options: string[];
    correct_index: number;
    explanation: string;
}

export type PracticeSkill = PracticeCategory | 'pretest';

export interface AdminPracticeSetView {
    id: number;
    skill: PracticeSkill;
    title: string;
    passage: string | null;
    transcript: string | null;
    audio_url: string | null;
    level_rules: { level: CefrLevel; min_percent: number }[];
    active: boolean;
    published_at: string | null;
}

export interface AdminPracticeQuestionView {
    type: 'mcq' | 'fill_blank';
    prompt: string;
    options: string[];
    correct_index: number | null;
    accepted: string[];
    explanation: string;
}

export interface AdminPracticeSetData {
    set: AdminPracticeSetView;
    questions: AdminPracticeQuestionView[];
}

export interface AdminMockSection {
    title: string;
    skill: Skill;
    minutes: number;
    directions: string;
    passage: string;
    questions: AdminQuestion[];
}

export interface AdminMockTest {
    id: number | null;
    title: string;
    published: boolean;
    sections: AdminMockSection[];
}

import { blankQuestion } from '@/lib/admin/content';
import type { AdminPracticeQuestionView, AdminPracticeSetView, AdminQuestion, PracticeSkill } from '@/types/admin';
import type { CefrLevel } from '@/types/dashboard';

export const ruleLevels: CefrLevel[] = ['A2', 'B1', 'B2', 'C1'];

export const hasQuestions = (skill: PracticeSkill) => skill !== 'written_expression' && skill !== 'speaking';

export const hasAudio = (skill: PracticeSkill) => skill === 'listening' || skill === 'pretest';

export const questionTypesFor = (skill: PracticeSkill) => (skill === 'listening' || skill === 'reading' ? (['choice'] as const) : (['choice', 'blank'] as const));

export const audioTypes = 'audio/mpeg,audio/wav,audio/x-wav,audio/ogg';

export const maxAudioBytes = 20 * 1024 * 1024;

export function toQuestions(views: AdminPracticeQuestionView[]): AdminQuestion[] {
    return views.map((view) => ({
        ...blankQuestion(),
        type: view.type === 'fill_blank' ? 'blank' : 'choice',
        prompt: view.prompt,
        options: view.type === 'mcq' ? view.options : blankQuestion().options,
        correct: view.correct_index ?? 0,
        answers: view.accepted,
        explanation: view.explanation,
    }));
}

function withoutTrailingBlanks(options: string[]) {
    const last = options.findLastIndex((option) => option.trim() !== '');

    return options.slice(0, Math.max(last + 1, 2));
}

const isBlank = (question: AdminQuestion) => !question.prompt?.trim() && !question.explanation?.trim() && (question.options ?? []).every((option) => !option.trim()) && !question.answers?.length;

export function questionsPayload(questions: AdminQuestion[] = []) {
    return questions
        .filter((question) => !isBlank(question))
        .map((question) =>
            question.type === 'blank'
                ? { type: 'fill_blank', prompt: question.prompt, accepted: question.answers, explanation: question.explanation }
                : { type: 'mcq', prompt: question.prompt, options: withoutTrailingBlanks(question.options), correct_index: question.correct, explanation: question.explanation },
        );
}

export function rulesPayload(skill: PracticeSkill, rules: Partial<Record<CefrLevel, number>> = {}) {
    return skill === 'pretest' ? ruleLevels.map((level) => ({ level, min_percent: rules[level] ?? 0 })) : [];
}

export function setStatus(set: Pick<AdminPracticeSetView, 'active' | 'published_at'>) {
    return set.active ? ('published' as const) : set.published_at ? ('hidden' as const) : ('draft' as const);
}

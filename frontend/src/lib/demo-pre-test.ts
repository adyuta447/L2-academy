import 'server-only';
import type { PreTestResult, PreTestState } from '@/types/pre-test';

const questions = [
    { prompt: 'She ___ to school every day.', options: ['go', 'goes', 'going', 'gone'], correct: 1 },
    { prompt: 'I have lived here ___ 2020.', options: ['for', 'from', 'since', 'at'], correct: 2 },
    { prompt: 'If it rains, we ___ at home.', options: ['will stay', 'stayed', 'would stayed', 'staying'], correct: 0 },
    { prompt: 'The report ___ by Friday.', options: ['must finish', 'must be finished', 'must finishing', 'must have finish'], correct: 1 },
    { prompt: 'Complete the sentence: They ___ playing football when it started to rain.', options: [], correct: 'were' },
];

export function demoPreTest(): PreTestState {
    return {
        taken: false,
        level: null,
        test: {
            id: 1,
            title: 'Placement test',
            passage: null,
            audio_url: null,
            questions: questions.map(({ prompt, options, correct }, i) => ({ id: i + 1, type: typeof correct === 'string' ? 'fill_blank' : 'mcq', prompt, options })),
        },
    };
}

export function demoPreTestResult(answers: { question_id: number; selected?: number; text?: string }[]): PreTestResult {
    const score = answers.filter(({ question_id, selected, text }) => {
        const correct = questions[question_id - 1]?.correct;

        return correct !== undefined && (typeof correct === 'string' ? text?.toLowerCase() === correct : selected === correct);
    }).length;

    return { score, total: questions.length, level: (['A1', 'A1', 'A2', 'B1', 'B2', 'C1'] as const)[score] };
}

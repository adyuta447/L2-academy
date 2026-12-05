import type { Answers } from '@/types/pre-test';

export function isAnswered(answer: Answers[number] | undefined) {
    return typeof answer === 'string' ? answer.trim() !== '' : answer !== undefined;
}

export function answerSheet(answers: Answers) {
    return Object.entries(answers)
        .filter(([, answer]) => isAnswered(answer))
        .map(([id, answer]) => ({ question_id: Number(id), ...(typeof answer === 'string' ? { text: answer.trim() } : { selected: answer }) }));
}

export function paragraphs(text: string) {
    return text.split(/\n+/).filter((part) => part.trim() !== '');
}

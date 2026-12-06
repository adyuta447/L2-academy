import 'server-only';
import { levels } from '@/lib/landing/content';
import type { CefrLevel, Skill } from '@/types/dashboard';
import type { AdminMaterial, AdminMaterialQuestion } from '@/types/admin';
import type { LearnData, Lesson, LessonQuizQuestion, LessonQuizResult, LessonStatus } from '@/types/learn';

const placement: CefrLevel = 'B1';
const doneInPlacement = 3;

const titles: Record<CefrLevel, [Skill, string][]> = {
    A1: [
        ['listening', 'Greetings and introductions'],
        ['reading', 'Signs and short notices'],
        ['writing', 'Filling in a simple form'],
        ['speaking', 'Talking about your day'],
    ],
    A2: [
        ['listening', 'Directions in a city'],
        ['reading', 'Messages from friends'],
        ['writing', 'A short email invitation'],
        ['speaking', 'Ordering food and drinks'],
    ],
    B1: [
        ['listening', 'Main idea in short talks'],
        ['reading', 'Finding the topic sentence'],
        ['writing', 'Linking ideas with connectors'],
        ['listening', 'Main idea in short conversations'],
        ['reading', 'Guessing words from context'],
        ['speaking', 'Giving reasons for an opinion'],
        ['writing', 'A paragraph with one clear point'],
        ['listening', 'Details and numbers in announcements'],
    ],
    B2: [
        ['reading', 'Inference in academic texts'],
        ['listening', 'Following a lecture'],
        ['writing', 'Comparing two viewpoints'],
        ['speaking', 'Discussing pros and cons'],
        ['reading', 'Reference words in long passages'],
    ],
    C1: [
        ['reading', 'Author purpose and tone'],
        ['listening', 'Implied meaning in discussions'],
        ['writing', 'An argument essay outline'],
        ['speaking', 'Presenting a short case'],
    ],
};

const quiz = [
    {
        prompt: 'What is the main idea of a talk usually tied to?',
        options: ['The first example the speaker gives', 'The point the speaker keeps returning to', 'The longest sentence in the talk', 'The last word the speaker says'],
        correct: 1,
        explanation: 'The main idea is the point the speaker keeps coming back to. Examples and numbers only support it.',
    },
    {
        prompt: 'A speaker says "The key thing to remember is..." What should you do?',
        options: ['Ignore it, it is filler', 'Write down the number that follows', 'Treat what follows as a likely main point', 'Wait for the next speaker'],
        correct: 2,
        explanation: 'Phrases such as "the key thing to remember" flag the point the speaker cares about most.',
    },
    {
        prompt: 'Which answer choice is usually a trap in main idea questions?',
        options: ['A choice that is true but only covers one detail', 'A choice that sums up the whole talk', 'A choice that uses simple words', 'A choice that repeats the question'],
        correct: 0,
        explanation: 'A choice that is true but covers only one detail is the classic trap. The main idea covers the whole talk.',
    },
];

const sections = [
    {
        heading: 'What the main idea is',
        body: [
            'The main idea is the one point the speaker wants you to leave with. Every example, number and story in the talk is there to support it.',
            'In TOEFL ITP Listening, main idea questions often start with "What is the talk mainly about?" or "What is the main topic of the conversation?"',
        ],
    },
    {
        heading: 'Where to listen for it',
        body: [
            'Speakers usually state the topic in the first few sentences, then come back to it at the end. Signal phrases such as "today I want to talk about" or "the key thing is" point straight at it.',
            'If you miss the opening, listen for the idea that keeps coming back. Details change, the main idea does not.',
        ],
    },
    {
        heading: 'Avoiding the detail trap',
        body: [
            'Wrong answers are often true statements from the talk that only cover one example. Ask yourself whether the choice could be the title of the whole talk. If it only fits one minute of it, it is a detail.',
        ],
    },
];

function lessonId(level: CefrLevel, index: number) {
    return (levels.indexOf(level) + 1) * 100 + index + 1;
}

function status(level: CefrLevel, index: number): LessonStatus {
    const offset = levels.indexOf(level) - levels.indexOf(placement);
    if (offset < 0) {
        return 'done';
    }
    if (offset > 0) {
        return 'locked';
    }
    if (index < doneInPlacement) {
        return 'done';
    }

    return index === doneInPlacement ? 'current' : 'locked';
}

function minutes(index: number) {
    return 8 + ((index * 5) % 9);
}

export function demoLearn(requested: string | null): LearnData {
    const level = levels.find((item) => item === requested) ?? placement;

    return {
        placement,
        level,
        levels: levels.map((item) => ({
            level: item,
            done: titles[item].filter((_, index) => status(item, index) === 'done').length,
            total: titles[item].length,
            locked: levels.indexOf(item) > levels.indexOf(placement),
        })),
        lessons: titles[level].map(([skill, title], index) => ({ id: lessonId(level, index), title, skill, position: index + 1, minutes: minutes(index), status: status(level, index) })),
    };
}

function findLesson(id: number) {
    for (const level of levels) {
        const index = titles[level].findIndex((_, i) => lessonId(level, i) === id);
        if (index >= 0) {
            return { level, index };
        }
    }

    return null;
}

export function demoLesson(id: number): Lesson | { message: string; redirect?: string } | undefined {
    const found = findLesson(id);
    if (!found) {
        return undefined;
    }
    const { level, index } = found;
    if (status(level, index) === 'locked') {
        return { message: 'Finish the lessons before this one to unlock it.', redirect: `/learn?level=${level}` };
    }
    const [skill, title] = titles[level][index];

    return {
        id,
        title,
        level,
        skill,
        minutes: minutes(index),
        position: index + 1,
        total: titles[level].length,
        intro: 'Find the one point a speaker wants you to remember, and skip the details that only support it.',
        audio: null,
        sections,
        video: { url: '', duration_seconds: 0, watched_seconds: 0, completed: true },
        quiz: { unlocked: true, answered: 0, total: quiz.length },
        done: status(level, index) === 'done',
        next_id: index + 1 < titles[level].length ? lessonId(level, index + 1) : null,
    };
}

export function demoLessonQuiz(id: number): { questions: LessonQuizQuestion[] } | undefined {
    return findLesson(id) ? { questions: quiz.map(({ prompt, options }, i) => ({ id: i + 1, prompt, options, result: null })) } : undefined;
}

export function demoQuizAnswer(id: number, questionId: number, selected: number): LessonQuizResult | undefined {
    const question = quiz[questionId - 1];

    return findLesson(id) && question ? { selected, correct: selected === question.correct, explanation: question.explanation } : undefined;
}

const isDraft = (level: CefrLevel, index: number) => level === 'C1' && index === titles.C1.length - 1;

function demoMaterial(level: CefrLevel, index: number): AdminMaterial {
    const [skill, title] = titles[level][index];

    return {
        id: lessonId(level, index),
        title,
        level,
        skill,
        position: index + 1,
        minutes: 12,
        video_url: null,
        intro: 'Find the one point a speaker wants you to remember, and skip the details that only support it.',
        published: !isDraft(level, index),
    };
}

export function demoAdminMaterials(): { materials: AdminMaterial[] } {
    return { materials: levels.flatMap((level) => titles[level].map((_, index) => demoMaterial(level, index))) };
}

export function demoAdminMaterial(id: number): { material: AdminMaterial; questions: AdminMaterialQuestion[] } | undefined {
    const found = findLesson(id);

    return found ? { material: demoMaterial(found.level, found.index), questions: quiz.map(({ prompt, options, correct, explanation }) => ({ prompt, options, correct_index: correct, explanation })) } : undefined;
}

import 'server-only';
import { levels } from '@/lib/landing/content';
import type { CefrLevel, Skill } from '@/types/dashboard';
import type { LessonStatus, QuizResult } from '@/types/learn';
import type { PracticeData, PracticeSet } from '@/types/practice';

const placement: CefrLevel = 'B1';

const sets: Record<CefrLevel, [Skill, string][]> = {
    A1: [
        ['reading', 'Everyday signs'],
        ['listening', 'Numbers and times'],
        ['writing', 'Basic word order'],
        ['speaking', 'Choosing a polite reply'],
        ['reading', 'Short personal notes'],
    ],
    A2: [
        ['listening', 'Short phone messages'],
        ['reading', 'Timetables and schedules'],
        ['writing', 'Past simple forms'],
        ['speaking', 'Asking for help'],
        ['reading', 'Short news items'],
    ],
    B1: [
        ['reading', 'Topic sentences'],
        ['listening', 'Short conversations'],
        ['writing', 'Connectors and linking words'],
        ['reading', 'Vocabulary in context'],
        ['listening', 'Main idea in short talks'],
        ['writing', 'Subject and verb agreement'],
        ['speaking', 'Giving reasons'],
        ['reading', 'Details in a passage'],
    ],
    B2: [
        ['reading', 'Inference questions'],
        ['listening', 'Longer conversations'],
        ['writing', 'Error recognition'],
        ['reading', 'Reference words'],
        ['listening', 'Academic talks'],
        ['writing', 'Parallel structure'],
    ],
    C1: [
        ['reading', 'Author purpose and tone'],
        ['listening', 'Implied meaning'],
        ['writing', 'Complex sentence structure'],
        ['reading', 'Long academic passages'],
        ['listening', 'Lecture details'],
        ['writing', 'Advanced error recognition'],
    ],
};

const doneCount: Partial<Record<CefrLevel, number>> = { A1: 3, A2: 2, B1: 4 };

const passage = {
    heading: 'Bees in the city',
    body: [
        'For most of the twentieth century, cities were seen as poor places for wild bees. Concrete covered the ground, and the few parks that existed were mowed so often that little could flower.',
        'Recent surveys tell a different story. In several European cities, researchers counted more bee species in gardens and along railway edges than in nearby farmland, where a single crop often covers the land for kilometres.',
        'The reason is variety. A city block may hold dozens of plant species that flower at different times, so bees find food from early spring to late autumn. Farmland, by contrast, offers a short burst of flowers followed by weeks with almost nothing.',
    ],
};

const questions = [
    {
        prompt: 'What is the passage mainly about?',
        options: ['Why cities can support many kinds of wild bees', 'How farmers protect bees from pesticides', 'Why parks in cities are mowed so often', 'How researchers count bee species'],
        correct: 0,
        explanation: 'The passage opens with the old view of cities, then spends two paragraphs on why cities now hold many bee species. Mowing and counting are details, not the whole passage.',
    },
    {
        prompt: 'The word "burst" in paragraph 3 is closest in meaning to',
        options: ['delay', 'short period', 'loud noise', 'wide area'],
        correct: 1,
        explanation: 'The words after it, "followed by weeks with almost nothing", contrast a brief time of flowers with a long empty one, so burst means a short period.',
    },
    {
        prompt: 'According to the passage, where did researchers find more bee species?',
        options: ['On farmland with a single crop', 'In gardens and along railway edges', 'Only in large city parks', 'In forests outside the city'],
        correct: 1,
        explanation: 'Paragraph 2 states it directly: more species were counted in gardens and along railway edges than in nearby farmland.',
    },
    {
        prompt: 'What can be inferred about farmland?',
        options: ['It has more flowers than cities all year', 'It is getting smaller every year', 'It may leave bees without food for part of the year', 'It is where most bee research takes place'],
        correct: 2,
        explanation: 'Paragraph 3 says farmland flowers briefly and then offers almost nothing for weeks, which suggests bees there go without food for part of the season.',
    },
    {
        prompt: 'Why does the author mention concrete and mowed parks in paragraph 1?',
        options: ['To describe the older view of cities as poor places for bees', 'To argue that parks should be mowed less', 'To compare European and American cities', 'To explain how bees build nests'],
        correct: 0,
        explanation: 'Paragraph 1 sets up the old belief that the rest of the passage then challenges. It does not argue for a change or compare countries.',
    },
];

function setId(level: CefrLevel, index: number) {
    return (levels.indexOf(level) + 1) * 100 + index + 1;
}

function status(level: CefrLevel, index: number): LessonStatus {
    const offset = levels.indexOf(level) - levels.indexOf(placement);
    if (offset > 0) {
        return 'locked';
    }
    const done = doneCount[level] ?? 0;
    if (index < done) {
        return 'done';
    }

    return offset === 0 && index === done ? 'current' : 'open';
}

function best(level: CefrLevel, index: number) {
    return status(level, index) === 'done' ? questions.length - (index % 3) : null;
}

function minutes(index: number) {
    return 6 + (index % 3) * 2;
}

export function demoPractice(requested: string | null): PracticeData {
    const level = levels.find((item) => item === requested) ?? placement;

    return {
        placement,
        level,
        levels: levels.map((item) => ({
            level: item,
            done: sets[item].filter((_, index) => status(item, index) === 'done').length,
            total: sets[item].length,
            locked: levels.indexOf(item) > levels.indexOf(placement),
        })),
        sets: sets[level].map(([skill, title], index) => ({ id: setId(level, index), title, skill, questions: questions.length, minutes: minutes(index), status: status(level, index), best: best(level, index) })),
    };
}

function findSet(id: number) {
    for (const level of levels) {
        const index = sets[level].findIndex((_, i) => setId(level, i) === id);
        if (index >= 0) {
            return { level, index };
        }
    }

    return null;
}

export function demoPracticeSet(id: number): PracticeSet | { message: string; redirect?: string } | undefined {
    const found = findSet(id);
    if (!found) {
        return undefined;
    }
    const { level, index } = found;
    if (status(level, index) === 'locked') {
        return { message: 'This practice set opens once you reach its level.', redirect: `/practice?level=${level}` };
    }
    const [skill, title] = sets[level][index];

    return {
        id,
        title,
        level,
        skill,
        minutes: minutes(index),
        position: index + 1,
        total: sets[level].length,
        intro: 'Read the passage, then answer the questions. Each answer comes with an explanation once you check.',
        audio: null,
        sections: [passage],
        questions: questions.map(({ prompt, options }, i) => ({ id: i + 1, prompt, options })),
        best: best(level, index),
        next_id: index + 1 < sets[level].length ? setId(level, index + 1) : null,
    };
}

export function demoPracticeCheck(id: number, answers: Record<string, number>): QuizResult | undefined {
    if (!findSet(id)) {
        return undefined;
    }
    const results = questions.map((question, i) => ({ question_id: i + 1, correct: question.correct, explanation: question.explanation }));

    return {
        score: results.filter((result) => answers[result.question_id] === result.correct).length,
        total: results.length,
        answers: results,
    };
}

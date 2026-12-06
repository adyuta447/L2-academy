import 'server-only';
import type { AdminPracticeSetData, AdminPracticeSetView } from '@/types/admin';
import type { PracticeCategory, PracticeResult, PracticeSet, PracticeSetSummary } from '@/types/practice';

const sets: [PracticeCategory, string, boolean][] = [
    ['reading', 'Bees in the city', true],
    ['reading', 'Topic sentences', false],
    ['listening', 'Short conversations', true],
    ['listening', 'Main idea in short talks', false],
    ['structure', 'Subject and verb agreement', true],
    ['structure', 'Parallel structure', false],
    ['written_expression', 'An opinion on city gardens', false],
];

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

const prompt = 'Some people think cities should turn empty lots into gardens. Do you agree? Give two reasons and an example for each.';

function find(id: number) {
    const found = sets[id - 1];

    return found && { skill: found[0], title: found[1], attempted: found[2] };
}

const graded = (skill: string) => skill !== 'written_expression' && skill !== 'speaking';

export function demoPractice(): { sets: PracticeSetSummary[] } {
    return { sets: sets.map(([skill, title, attempted], i) => ({ id: i + 1, skill, title, attempted, questions_count: graded(skill) ? questions.length : 0 })) };
}

export function demoPracticeSet(id: number): { set: PracticeSet } | undefined {
    const set = find(id);
    if (!set) {
        return undefined;
    }

    return {
        set: {
            id,
            skill: set.skill,
            title: set.title,
            passage: set.skill === 'written_expression' ? prompt : [passage.heading, ...passage.body].join('\n\n'),
            audio_url: null,
            questions: graded(set.skill) ? questions.map(({ prompt: text, options }, i) => ({ id: i + 1, type: 'mcq' as const, prompt: text, options })) : [],
        },
    };
}

export function demoPracticeSubmit(id: number, answers: { question_id: number; selected?: number }[]): { result: PracticeResult } | undefined {
    if (!find(id)) {
        return undefined;
    }
    const items = questions.map(({ prompt: text, options, correct, explanation }, i) => {
        const selected = answers.find((answer) => answer.question_id === i + 1)?.selected ?? null;

        return { id: i + 1, type: 'mcq' as const, prompt: text, options, selected, text: null, correct: selected === correct, correct_index: correct, accepted: [], explanation };
    });

    return { result: { score: items.filter((item) => item.correct).length, total: items.length, transcript: null, items } };
}

function view(id: number): AdminPracticeSetView | undefined {
    const set = find(id);

    return set && { id, skill: set.skill, title: set.title, passage: demoPracticeSet(id)?.set.passage ?? null, transcript: null, audio_url: null, level_rules: [], active: id !== 2 && id !== 6, published_at: id === 6 ? null : new Date().toISOString() };
}

export function demoAdminPracticeSets(): { sets: AdminPracticeSetView[] } {
    return { sets: sets.map((_, i) => view(i + 1)!) };
}

export function demoAdminPracticeSet(id: number): AdminPracticeSetData | undefined {
    const set = view(id);

    return set && { set, questions: graded(set.skill) ? questions.map(({ prompt: text, options, correct, explanation }) => ({ type: 'mcq' as const, prompt: text, options, correct_index: correct, accepted: [], explanation })) : [] };
}

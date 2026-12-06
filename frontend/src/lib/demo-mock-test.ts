import 'server-only';
import type { CefrLevel } from '@/types/dashboard';
import type { AdminItem, AdminMockTest } from '@/types/admin';
import type { MockResult, MockSection, MockTest, MockTestData } from '@/types/mock-test';

const tests = [
    { id: 1, title: 'Mock test 1', last_score: 487 },
    { id: 2, title: 'Mock test 2', last_score: 513 },
    { id: 3, title: 'Mock test 3', last_score: null },
    { id: 4, title: 'Mock test 4', last_score: null },
];

type DemoQuestion = { prompt: string; options: string[]; correct: number; explanation: string; transcript?: string };

const content: (Omit<MockSection, 'questions'> & { max: number; questions: DemoQuestion[] })[] = [
    {
        id: 1,
        title: 'Listening Comprehension',
        skill: 'listening',
        minutes: 6,
        max: 68,
        directions: 'Play each short conversation, then choose the best answer. In the real test every recording plays only once, so try to listen just once here too.',
        passage: null,
        questions: [
            {
                transcript: 'Woman: "Have you finished the lab report yet?" Man: "I would have, if the printer in the library had been working."',
                prompt: 'What does the man mean?',
                options: ['He has already handed in the report', 'He could not print the report', 'He did not go to the library', 'He does not need a printer'],
                correct: 1,
                explanation: '"I would have, if the printer had been working" means he did not finish because the printer was broken.',
            },
            {
                transcript: 'Man: "I am thinking of taking the 8 a.m. statistics class." Woman: "You? You can barely make it to your 10 o\'clock."',
                prompt: 'What does the woman imply?',
                options: ['The man should take the class at 10', 'The man has trouble getting up early', 'The statistics class is full', 'She is also taking statistics'],
                correct: 1,
                explanation: 'She points out that he struggles even with a 10 o\'clock class, so an 8 a.m. class would be hard for him.',
            },
            {
                transcript: 'Woman: "Do you want to get dinner after the seminar?" Man: "I wish I could, but my sister is flying in tonight."',
                prompt: 'What will the man probably do tonight?',
                options: ['Have dinner with the woman', 'Attend another seminar', 'Meet his sister', 'Take a flight'],
                correct: 2,
                explanation: 'He turns down dinner because his sister is arriving, so he will most likely go to meet her.',
            },
            {
                transcript: 'Man: "This bookshelf is impossible to put together." Woman: "Why not look at the instructions instead of guessing?"',
                prompt: 'What does the woman suggest?',
                options: ['Buying a different bookshelf', 'Reading the instructions', 'Asking a friend for help', 'Guessing which part goes where'],
                correct: 1,
                explanation: 'She asks why he does not look at the instructions, which is a polite way of telling him to read them.',
            },
        ],
    },
    {
        id: 2,
        title: 'Structure and Written Expression',
        skill: 'writing',
        minutes: 5,
        max: 68,
        directions: 'Choose the word or phrase that completes the sentence, or the part of the sentence that must be changed.',
        passage: null,
        questions: [
            {
                prompt: '_____ the largest hot desert in the world, the Sahara covers much of North Africa.',
                options: ['It is', 'As', 'Because it', 'Which is'],
                correct: 1,
                explanation: 'The sentence already has a subject and verb (the Sahara covers). The gap needs a phrase that describes the Sahara, and "As" introduces one.',
            },
            {
                prompt: 'The committee _____ its decision after a long discussion.',
                options: ['announcing', 'have announced', 'announced', 'to announce'],
                correct: 2,
                explanation: 'The sentence needs a main verb. The committee acts as one group here, so announced fits. Announcing and to announce are not full verbs.',
            },
            {
                prompt: 'Which part must be changed? "Each of the paintings in the gallery were restored last year."',
                options: ['Each of', 'in the gallery', 'were restored', 'last year'],
                correct: 2,
                explanation: 'The subject is each, which is singular, so the verb must be was restored.',
            },
            {
                prompt: 'Which part must be changed? "Bees play an important role in pollinate many food crops."',
                options: ['play', 'an important role', 'pollinate', 'food crops'],
                correct: 2,
                explanation: 'After the preposition in, the verb needs the -ing form: in pollinating.',
            },
        ],
    },
    {
        id: 3,
        title: 'Reading Comprehension',
        skill: 'reading',
        minutes: 10,
        max: 67,
        directions: 'Read the passage, then answer the questions about it. Answer from what the passage states or implies.',
        passage: {
            heading: 'The first public libraries',
            body: [
                'Before the nineteenth century, most libraries belonged to universities, churches or wealthy collectors, and ordinary people rarely had the chance to borrow a book. Some towns had subscription libraries, but members paid a yearly fee that many workers could not afford.',
                'This began to change in the middle of the century, when several countries passed laws allowing towns to fund libraries from local taxes. Supporters argued that free access to books would improve education and give working people a better use of their evenings.',
                'The new libraries were not welcomed everywhere. Some taxpayers objected to the cost, and a few critics feared that readers would choose light novels over serious study. Even so, the number of public libraries grew steadily, and by the end of the century they had become a familiar part of town life.',
            ],
        },
        questions: [
            {
                prompt: 'What does the passage mainly discuss?',
                options: ['How universities collected rare books', 'The rise of libraries open to the public', 'Why novels became popular', 'How library fees were calculated'],
                correct: 1,
                explanation: 'Every paragraph follows one thread: how libraries went from private collections to free public ones.',
            },
            {
                prompt: 'The word "afford" in paragraph 1 is closest in meaning to',
                options: ['pay for', 'agree with', 'borrow', 'understand'],
                correct: 0,
                explanation: 'Members paid a yearly fee that workers could not afford, meaning they could not pay for it.',
            },
            {
                prompt: 'According to the passage, how were the new libraries paid for?',
                options: ['By wealthy collectors', 'By yearly member fees', 'By local taxes', 'By universities'],
                correct: 2,
                explanation: 'Paragraph 2 says new laws allowed towns to fund libraries from local taxes.',
            },
            {
                prompt: 'Why does the author mention light novels in paragraph 3?',
                options: ['To show what readers preferred', 'To give one reason some people opposed the libraries', 'To explain how libraries chose books', 'To compare libraries in different countries'],
                correct: 1,
                explanation: 'Critics feared readers would pick light novels over study, which was one objection to the libraries.',
            },
        ],
    },
];

const questionId = (sectionId: number, index: number) => sectionId * 100 + index + 1;
const questionCount = content.reduce((sum, section) => sum + section.questions.length, 0);
const minutes = content.reduce((sum, section) => sum + section.minutes, 0);

function level(score: number): CefrLevel {
    if (score >= 627) return 'C1';
    if (score >= 543) return 'B2';
    if (score >= 460) return 'B1';
    if (score >= 337) return 'A2';

    return 'A1';
}

export function demoMockTests(): MockTestData {
    const scores = tests.map((test) => test.last_score).filter((score) => score !== null);
    const latest = scores.at(-1);

    return {
        access: true,
        latest: latest === undefined ? null : { score: latest, level: level(latest), best: Math.max(...scores) },
        tests: tests.map((test) => ({ ...test, sections: content.length, questions: questionCount, minutes, status: test.last_score === null ? 'open' : 'done' })),
    };
}

export function demoMockTest(id: number): MockTest | undefined {
    const test = tests.find((item) => item.id === id);
    if (!test) {
        return undefined;
    }

    return {
        ...test,
        sections: content.map((section) => ({
            id: section.id,
            title: section.title,
            skill: section.skill,
            minutes: section.minutes,
            directions: section.directions,
            passage: section.passage,
            questions: section.questions.map((question, index) => ({ id: questionId(section.id, index), prompt: question.prompt, options: question.options, audio: question.transcript ? `/audio/mock/listening-${index + 1}.mp3` : null, transcript: question.transcript ?? null })),
        })),
    };
}

export function demoMockSubmit(id: number, answers: Record<string, number>): MockResult | undefined {
    if (!tests.some((item) => item.id === id)) {
        return undefined;
    }
    const sections = content.map((section) => {
        const correct = section.questions.filter((question, index) => answers[questionId(section.id, index)] === question.correct).length;

        return { id: section.id, correct, total: section.questions.length, scaled: Math.round(31 + (correct / section.questions.length) * (section.max - 31)) };
    });
    const score = Math.round((sections.reduce((sum, section) => sum + section.scaled, 0) * 10) / 3);

    return {
        score,
        level: level(score),
        sections,
        answers: content.flatMap((section) => section.questions.map((question, index) => ({ question_id: questionId(section.id, index), correct: question.correct, explanation: question.explanation }))),
    };
}

export function demoAdminMockTests(): { items: AdminItem[] } {
    return { items: tests.map((test) => ({ id: test.id, title: test.title, skill: 'listening', detail: `${questionCount} questions`, published: test.id !== 4 })) };
}

export function demoAdminMockTest(id: number): AdminMockTest | undefined {
    const test = tests.find((item) => item.id === id);
    if (!test) {
        return undefined;
    }

    return {
        id: test.id,
        title: test.title,
        published: test.id !== 4,
        sections: content.map((section) => ({
            title: section.title,
            skill: section.skill,
            minutes: section.minutes,
            directions: section.directions,
            passage: section.passage ? [`## ${section.passage.heading}`, ...section.passage.body].join('\n\n') : '',
            questions: section.questions.map((question, index) => ({
                type: 'choice',
                prompt: question.prompt,
                options: question.options,
                correct: question.correct,
                answers: [],
                explanation: question.explanation,
                audio_url: question.transcript ? `/audio/mock/listening-${index + 1}.mp3` : '',
                transcript: question.transcript ?? '',
            })),
        })),
    };
}

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import {
    book,
    chart,
    flag,
    flame,
    headphones,
    mic,
    pencil,
    bell,
    arrow,
} from "@/components/atoms/pixel-art";
import type { Sprite } from "@/components/atoms/pixel-art";
import type { LandingPage } from "@/types/landing";

export const site = {
    name: "L2 Academy",
    description:
        "Learn English from A1 to C1 and prepare for TOEFL ITP with lessons, practice and timed mock tests.",
};

export const nav: readonly { id: string; label: string; page?: LandingPage }[] =
    [
        { id: "top", label: "Home", page: "home" },
        { id: "about", label: "About", page: "about" },
        { id: "programs", label: "Programs" },
        { id: "features", label: "Features" },
        { id: "blog", label: "Blog", page: "blog" },
        { id: "faq", label: "FAQ" },
    ];

export const meta: Record<LandingPage, { title: string; description: string }> =
    {
        home: {
            title: "English and TOEFL ITP prep",
            description: site.description,
        },
        about: {
            title: "About",
            description:
                "What L2 Academy is, how learning works here, and the team behind it.",
        },
        blog: {
            title: "Blog",
            description:
                "Short reads on English, study habits and TOEFL ITP preparation.",
        },
    };

export const levels = ["A1", "A2", "B1", "B2", "C1"] as const;

export const hero = {
    lines: ["Learn smarter.", "Grow further."],
    body: "Your learning journey starts here. Build your English skills, prepare for TOEFL ITP, and track your progress through a more structured and interactive learning experience.",
    chips: ["Pre-test placement", "Levels A1 to C1", "TOEFL ITP mock tests"],
};

export const aboutHero = {
    tag: "About L2",
    lines: ["Second language.", "Next level."],
    greetings: [
        "Halo",
        "Hello",
        "Hola",
        "Bonjour",
        "Ciao",
        "Hallo",
        "Olá",
        "Konnichiwa",
    ],
    body: "L2 Academy is where you build the language you are learning and take the next step up from where you are today, one clear lesson at a time.",
    meanings: [
        {
            term: "L2 in linguistics",
            text: "A second language: one you learn after your first.",
        },
        {
            term: "L2 on this platform",
            text: "Level two: the step after the one you are on now.",
        },
    ],
};

export const about = {
    heading: "Progress you can see.",
    lead: "L2 Academy is a learning platform for people who want to see their English improve, lesson by lesson.",
    body: "You start from your real level, follow materials in a clear order, practise until it sticks, and check yourself against timed tests. Every finished step is counted, so the next one is always in sight.",
    points: [
        {
            title: "Guided learning",
            text: "A set path from your level, so you never wonder what to study next.",
        },
        {
            title: "Structured materials",
            text: "Lessons grouped by skill and level, including video lessons.",
        },
        {
            title: "Interactive exercises",
            text: "Practice with answer checking and explanations.",
        },
        {
            title: "Progress monitoring",
            text: "Materials, exercises and mock tests tracked in one place.",
        },
        {
            title: "Exam preparation",
            text: "Timed TOEFL ITP mock tests with performance evaluation.",
        },
    ],
};

export type Skill = { name: string; sprite: Sprite };

export const programs = {
    heading: "Two paths. One climb.",
    language: {
        name: "Language",
        summary:
            "English for real progress: four skills, five levels, and focused TOEFL ITP preparation.",
        skills: [
            { name: "Listening", sprite: headphones },
            { name: "Reading", sprite: book },
            { name: "Writing", sprite: pencil },
            { name: "Speaking", sprite: mic },
        ] satisfies Skill[],
        extras: [
            "Structured learning materials by skill and level",
            "TOEFL ITP mock tests with timed sections",
        ],
    },
    logic: {
        name: "Logic",
        summary:
            "The second path inside L2, built around patterns and problem solving. Its lessons are still being designed, and we will share them here when they are ready.",
        puzzleLabel: "Warm-up: what comes next?",
    },
};

export const journey = {
    heading: "Step by step.",
    steps: [
        {
            title: "Know your level",
            text: "Start with a pre-test that places your English on the A1 to C1 scale, so your first lesson fits where you really are.",
            tag: "Pre-test",
            sprite: flag,
        },
        {
            title: "Learn step by step",
            text: "Materials are organised by skill, by level and by lesson, including video lessons. Each finished lesson ends with three short quizzes that check you understood it.",
            tag: "3 quizzes per lesson",
            sprite: book,
        },
        {
            title: "Practise your skills",
            text: "Work through listening, reading, writing and speaking practice, with answer checking and explanations where the exercise supports them.",
            tag: "4 skills",
            sprite: headphones,
        },
        {
            title: "Test your progress",
            text: "Sit TOEFL ITP mock tests with listening, reading and writing sections, each on its own timer, and get an evaluation of how you performed.",
            tag: "Timed sections",
            sprite: flame,
        },
    ],
};

export const features = {
    heading: "All in one place.",
    dashboard: {
        title: "Learning dashboard",
        text: "Your level, finished materials, practice questions, mock tests, an activity calendar and your daily streak, on one screen.",
    },
    resume: {
        title: "Pick up where you left off",
        text: "Open L2 and continue from the last material you opened.",
    },
    progress: {
        title: "Learning progress",
        text: "See how far you are across every part of the course.",
        bars: [
            { label: "Materials", value: 0.62 },
            { label: "Exercises", value: 0.48 },
            { label: "Mock tests", value: 0.25 },
            { label: "Completion", value: 0.41 },
        ],
    },
    subscription: {
        title: "Subscription tracking",
        text: "For subscribers: days left in your plan, materials left to finish, and reminders to complete your practice.",
    },
    sequence: {
        title: "Structured learning",
        text: "Lessons open in order. Finish the current material and its three short quizzes to unlock the next one.",
    },
};

export const toefl = {
    heading: "Ready for test day.",
    lead: "A focused track for TOEFL ITP: practise each section on its own, then put them together under time pressure.",
    items: [
        {
            title: "Listening practice",
            text: "Short and long talks, with transcripts to check what you missed.",
        },
        {
            title: "Reading practice",
            text: "Passages and question types you will meet in the test.",
        },
        {
            title: "Writing practice",
            text: "Practice for the written section, with explanations for each answer.",
        },
        {
            title: "Timed mock tests",
            text: "Full mock tests with every section on its own clock.",
        },
        {
            title: "Answer explanations",
            text: "Why the right answer is right, and why the others are not.",
        },
        {
            title: "Listening transcripts",
            text: "Read the audio after you answer.",
        },
        {
            title: "PDF export",
            text: "Save supported exercises as PDF for offline study.",
        },
        {
            title: "Performance evaluation",
            text: "An evaluation of your results and proficiency after each test.",
        },
    ],
    sections: [
        {
            name: "Listening",
            label: "Question 7 · Short talk",
            prompt: "What does the woman suggest the man do?",
            options: [
                "Ask for more time",
                "Skip the lecture",
                "Start the essay tonight",
                "Change his topic",
            ],
            answer: 2,
            explanation:
                'She says: "If you start tonight, you will have the weekend to revise."',
        },
        {
            name: "Reading",
            label: "Question 12 · Vocabulary",
            passage:
                "Coral reefs cover less than one percent of the ocean floor, yet they support about a quarter of all marine species. Many reef fish rely on the coral for shelter and food.",
            highlight: "shelter",
            prompt: 'The word "shelter" in the passage is closest in meaning to',
            options: ["protection", "light", "warmth", "space"],
            answer: 0,
            explanation:
                "Fish hide in the coral to stay safe, so shelter here means protection.",
        },
        {
            name: "Writing",
            label: "Question 3 · Find the error",
            parts: [
                "The number of",
                "students who takes",
                "the test has grown",
                "every year.",
            ],
            prompt: "Which underlined part must be changed?",
            answer: 1,
            explanation:
                "Who refers to students, which is plural, so the verb should be take.",
        },
    ],
    disclaimer:
        "TOEFL and TOEFL ITP are registered trademarks of ETS. L2 Academy is not affiliated with or endorsed by ETS, and mock test results are practice estimates, not official scores.",
};

export const motivation = {
    heading: "Small steps add up.",
    lead: "Progress is easier to keep when you can see it. L2 turns every session into something you can count.",
    stops: [
        {
            title: "Learning streaks",
            text: "Keep a daily streak alive by studying a little every day.",
            sprite: flame,
        },
        {
            title: "Progress tracking",
            text: "Watch materials, exercises and tests add up.",
            sprite: chart,
        },
        {
            title: "Completion milestones",
            text: "Mark the moment you finish a level or a skill.",
            sprite: flag,
        },
        {
            title: "Learning reminders",
            text: "Get nudged when practice is waiting for you.",
            sprite: bell,
        },
        {
            title: "What to learn next",
            text: "Suggestions for the material that comes next.",
            sprite: arrow,
        },
    ],
};

export type Post = {
    title: string;
    category: string;
    excerpt: string;
    image: string;
    alt: string;
    sample: true;
};

export const blogHero = {
    tag: "L2 Blog",
    lines: ["Read a little.", "Learn a lot."],
    body: "Short, practical reads on English, study habits and TOEFL ITP, sized to fit between two lessons.",
    words: ["vocabulary", "main idea", "inference"],
};

export const blog = {
    heading: "Reading list.",
    lead: "Articles on English, study habits and TOEFL ITP. The posts below are sample previews of the kind of writing planned for the blog.",
    categories: ["TOEFL ITP", "Vocabulary", "Reading", "Study habits"],
    posts: [
        {
            title: "How a TOEFL ITP mock test is structured",
            category: "TOEFL ITP",
            excerpt:
                "What each section asks of you, how the timing works, and how to use a mock test to plan your next week of study.",
            image: "/images/landing/180.jpg",
            alt: "Laptop and an open notebook with handwritten notes on a wooden desk",
            sample: true,
        },
        {
            title: "Building a daily vocabulary habit",
            category: "Vocabulary",
            excerpt: "Ten new words a day, reviewed the right way.",
            image: "/images/landing/24.jpg",
            alt: "An open book lying on a table in soft light",
            sample: true,
        },
        {
            title: "Reading faster without losing the thread",
            category: "Reading",
            excerpt: "Skimming, scanning and when to slow down.",
            image: "/images/landing/464.jpg",
            alt: "Notebook with printed text next to a pen on a wooden table",
            sample: true,
        },
        {
            title: "Planning a study week that you keep",
            category: "Study habits",
            excerpt: "Short sessions, fixed times, visible progress.",
            image: "/images/landing/445.jpg",
            alt: "A laptop on a white desk beside a bright window",
            sample: true,
        },
    ] satisfies Post[],
};

export const faq = {
    heading: "Questions, answered.",
    items: [
        {
            q: "What is L2 Academy?",
            a: "An online learning platform for English skills and TOEFL ITP preparation, with structured materials, practice exercises, mock tests and progress tracking. Logic is a second learning path that is still being designed.",
        },
        {
            q: "How do I know which level to start from?",
            a: "You take a pre-test when you start. It places your English on the A1 to C1 scale, and your learning path begins from that level.",
        },
        {
            q: "Can I skip ahead to later lessons?",
            a: "No. Lessons open in order: you finish the current material and its three short quizzes, and the next lesson unlocks.",
        },
        {
            q: "What is inside a TOEFL ITP mock test?",
            a: "Listening, reading and writing sections, each with its own timer, followed by an evaluation of your performance and proficiency.",
        },
        {
            q: "Is L2 connected to ETS or the official TOEFL test?",
            a: "No. L2 is an independent learning platform. Mock tests are for practice and their results are estimates, not official scores.",
        },
        {
            q: "What will the Logic path include?",
            a: "Its curriculum has not been announced yet. This page will be updated with the details when they are ready.",
        },
    ],
};

export const team: {
    heading: string;
    lead: string;
    members: {
        name: string;
        role: string;
        bio: string;
        photo?: string;
        instagram?: string;
        linkedin?: string;
        placeholder?: boolean;
    }[];
} = {
    heading: "Meet the team.",
    lead: "A small team of teachers and builders working on how English is learned, practised and tested.",
    members: [
        {
            name: "Team member",
            role: "Role to be added",
            bio: "A short bio about this person will appear here.",
            placeholder: true,
        },
        {
            name: "Naufal Agha Nasrivai",
            role: "Marketing & english teacher",
            bio: "Teaches English and helps more learners find L2.",
            instagram: "https://www.instagram.com/naufalagh/",
            linkedin: "https://www.linkedin.com/in/naufal-nasrivai-296051340/",
        },
        {
            name: "Muhammad Alfaridzi",
            role: "Developer & Logic Teacher",
            bio: "Builds the platform and teaches logic.",
            instagram: "https://www.instagram.com/alfr.dz1/",
            linkedin:
                "https://www.linkedin.com/in/muhammad-alfaridzi-810842348/",
        },
        {
            name: "Jan Agra Adyuta H.",
            role: "Developer & Co-Partner",
            bio: "Builds how L2 looks and feels, in partnership with Arkakode.",
            instagram: "https://www.instagram.com/atuuuy_/",
            linkedin: "https://www.linkedin.com/in/jan-agra-adyuta-harnowo/",
        },
    ],
};

export const cta = {
    heading: "Ready to level up?",
    body: "Start your journey with L2 Academy and make every learning session count.",
};

export const credits = [
    {
        author: "Alejandro Escamilla",
        source: "https://unsplash.com/photos/LNRyGwIJr5c",
    },
    {
        author: "Galymzhan Abdugalimov",
        source: "https://unsplash.com/photos/ICW6QYOcdlg",
    },
    {
        author: "Aleksi Tappura",
        source: "https://unsplash.com/photos/mCg0ZgD7BgU",
    },
    { author: "Noe Araujo", source: "https://unsplash.com/photos/ChY016PARQY" },
];

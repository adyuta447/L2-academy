import { levels } from "@/lib/landing/content";
import type { CefrLevel, Skill } from "@/types/dashboard";
import type {
    AdminLesson,
    AdminMockTest,
    AdminQuestion,
    QuestionType,
} from "@/types/admin";

export const levelOptions = levels.map((level) => ({
    value: level,
    label: level,
}));

export const skillOptions: { value: Skill; label: string }[] = [
    { value: "listening", label: "Listening" },
    { value: "reading", label: "Reading" },
    { value: "writing", label: "Writing" },
    { value: "speaking", label: "Speaking" },
];

export const questionTypes: Record<QuestionType, string> = {
    choice: "Multiple choice",
    blank: "Fill in the blank",
    prompt: "Writing prompt",
};

export const blankQuestion = (): AdminQuestion => ({
    type: "choice",
    prompt: "",
    options: ["", "", "", ""],
    correct: 0,
    answers: [],
    explanation: "",
    audio_url: "",
    transcript: "",
});

export const blankLesson = (level: CefrLevel = "A1"): AdminLesson => ({
    id: null,
    title: "",
    level,
    skill: "listening",
    position: 1,
    minutes: 0,
    video_url: null,
    intro: "",
    published: false,
    quiz: [blankQuestion(), blankQuestion(), blankQuestion()],
});

export const blankMockTest = (): AdminMockTest => ({
    id: null,
    title: "",
    published: false,
    sections: [
        {
            title: "Listening Comprehension",
            skill: "listening",
            minutes: 35,
            directions: "",
            passage: "",
            questions: [blankQuestion()],
        },
        {
            title: "Structure and Written Expression",
            skill: "writing",
            minutes: 25,
            directions: "",
            passage: "",
            questions: [blankQuestion()],
        },
        {
            title: "Reading Comprehension",
            skill: "reading",
            minutes: 55,
            directions: "",
            passage: "",
            questions: [blankQuestion()],
        },
    ],
});

type Tree = Record<string, unknown>;

export function nest(values: Record<string, unknown>): Tree {
    const root: Tree = {};
    for (const [key, value] of Object.entries(values)) {
        const path = key.replace(/\]/g, "").split("[");
        let node = root;
        path.forEach((part, index) => {
            if (index === path.length - 1) {
                node[part] = value;
                return;
            }
            node[part] ??= /^\d+$/.test(path[index + 1]) ? [] : {};
            node = node[part] as Tree;
        });
    }

    return root;
}

const numeric = new Set([
    "correct",
    "position",
    "minutes",
    "A1",
    "A2",
    "B1",
    "B2",
    "C1",
]);

function tidy(value: unknown, key = ""): unknown {
    if (numeric.has(key) && typeof value === "string") {
        return Number(value);
    }
    if (key === "answers" && typeof value === "string") {
        return value
            .split("\n")
            .map((answer) => answer.trim())
            .filter(Boolean);
    }
    if (Array.isArray(value)) {
        return value
            .filter((item) => item !== undefined)
            .map((item) => tidy(item));
    }
    if (value && typeof value === "object" && !(value instanceof File)) {
        return Object.fromEntries(
            Object.entries(value).map(([name, item]) => [
                name,
                tidy(item, name),
            ]),
        );
    }

    return value;
}

export function contentPayload(values: Record<string, unknown>): Tree {
    const data = tidy(nest(values)) as Tree;

    return { ...data, published: data.published === true };
}

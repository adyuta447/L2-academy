import { blankQuestion } from "@/lib/admin/content";
import { levels } from "@/lib/landing/content";
import type {
    AdminLesson,
    AdminLevelList,
    AdminMaterial,
    AdminMaterialQuestion,
    AdminQuestion,
} from "@/types/admin";

export const quizSize = 3;

export function materialLevelList(
    materials: AdminMaterial[],
    requested: unknown,
): AdminLevelList {
    const level = levels.find((item) => item === requested) ?? "A1";
    const at = (item: string) =>
        materials.filter((material) => material.level === item);

    return {
        level,
        levels: levels.map((item) => ({
            level: item,
            done: at(item).filter((material) => material.published).length,
            total: at(item).length,
            locked: false,
        })),
        items: at(level).map(
            ({
                id,
                title,
                skill,
                position,
                published,
                video_url,
                minutes,
            }) => ({
                id,
                title,
                skill,
                position,
                published,
                detail: video_url ? `${minutes} min` : "no video yet",
            }),
        ),
    };
}

export function toLesson(
    material: AdminMaterial,
    questions: AdminMaterialQuestion[],
): AdminLesson {
    const quiz = questions.map(
        ({ prompt, options, correct_index, explanation }) => ({
            ...blankQuestion(),
            prompt,
            options,
            correct: correct_index,
            explanation,
        }),
    );

    return {
        ...material,
        quiz: [
            ...quiz,
            ...Array.from(
                { length: Math.max(0, quizSize - quiz.length) },
                blankQuestion,
            ),
        ],
    };
}

export function quizPayload(
    quiz: Pick<
        AdminQuestion,
        "prompt" | "options" | "correct" | "explanation"
    >[],
): AdminMaterialQuestion[] {
    return quiz.map(({ prompt, options, correct, explanation }) => ({
        prompt,
        options: options.slice(
            0,
            options.findLastIndex((option) => option.trim() !== "") + 1,
        ),
        correct_index: correct,
        explanation,
    }));
}

export function isBlankQuiz(quiz: AdminMaterialQuestion[]): boolean {
    return quiz.every(
        ({ prompt, options, explanation }) =>
            prompt.trim() === "" &&
            options.length === 0 &&
            explanation.trim() === "",
    );
}

export function nextPosition(
    materials: Pick<AdminMaterial, "level" | "skill" | "position">[],
    level: string,
    skill: string,
): number {
    return (
        Math.max(
            0,
            ...materials
                .filter(
                    (material) =>
                        material.level === level && material.skill === skill,
                )
                .map((material) => material.position),
        ) + 1
    );
}

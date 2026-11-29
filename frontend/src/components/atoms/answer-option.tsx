"use client";

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { answerLetter } from "@/lib/landing/answer-letter";

interface AnswerOptionProps {
    index: number;
    label: string;
    picked: boolean;
    state: "idle" | "right" | "wrong";
    onPick: () => void;
}

export function AnswerOption({
    index,
    label,
    picked,
    state,
    onPick,
}: AnswerOptionProps) {
    return (
        <button
            type="button"
            aria-pressed={picked}
            data-state={state}
            onClick={onPick}
            className="l2-mock-option notch flex w-full items-center gap-3 px-3 py-2.5 text-left text-[0.9375rem]"
        >
            <span className="l2-pixel w-4">{answerLetter(index)}</span>
            {label}
        </button>
    );
}

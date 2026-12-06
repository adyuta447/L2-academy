/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import type { ReactNode } from 'react';
import { AnswerOption } from '@/components/atoms/answer-option';
import { Notice } from '@/components/atoms/notice';
import { answerLetter } from '@/lib/landing/answer-letter';
import type { QuizQuestion } from '@/types/learn';

interface QuestionItemProps {
    question: QuizQuestion;
    label: string;
    picked?: number;
    checked?: { correct: number | null; explanation?: string };
    onPick?: (index: number) => void;
    children?: ReactNode;
}

export function QuestionItem({ question, label, picked, checked, onPick, children }: QuestionItemProps) {
    const promptId = `question-${question.id}`;

    return (
        <div>
            {children}
            <p id={promptId} className="font-semibold">
                <span className="l2-pixel mr-2 text-l2-royal">{label}</span>
                {question.prompt}
            </p>
            <div role="group" aria-labelledby={promptId} className="mt-3 grid gap-2">
                {question.options.map((option, index) => (
                    <AnswerOption
                        key={option}
                        index={index}
                        label={option}
                        picked={picked === index}
                        state={!checked ? 'idle' : index === checked.correct ? 'right' : picked === index ? 'wrong' : 'idle'}
                        onPick={() => !checked && onPick?.(index)}
                    />
                ))}
            </div>
            {checked && (
                <Notice className="mt-3 max-w-[68ch]">
                    <span className="l2-pixel mr-2 text-l2-royal">{picked === checked.correct ? 'Correct' : checked.correct === null ? 'Not quite' : picked === undefined ? `Not answered, answer: ${answerLetter(checked.correct)}` : `Answer: ${answerLetter(checked.correct)}`}</span>
                    {checked.explanation}
                </Notice>
            )}
        </div>
    );
}

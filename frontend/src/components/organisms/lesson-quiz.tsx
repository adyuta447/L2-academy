/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { useState } from 'react';
import { Cta } from '@/components/atoms/cta';
import { PixelButton } from '@/components/atoms/pixel-button';
import { Panel } from '@/components/molecules/panel';
import { QuestionItem } from '@/components/molecules/question-item';
import { useVisit } from '@/hooks/use-visit';
import { api } from '@/lib/api/endpoints';
import type { DashboardAction } from '@/types/dashboard';
import type { LessonQuizQuestion, LessonQuizResult } from '@/types/learn';

interface LessonQuizProps {
    lessonId: number;
    questions: LessonQuizQuestion[];
    finish: DashboardAction;
}

export function LessonQuiz({ lessonId, questions, finish }: LessonQuizProps) {
    const visit = useVisit();
    const [picks, setPicks] = useState<Record<number, number>>({});
    const [results, setResults] = useState<Record<number, LessonQuizResult>>(() =>
        Object.fromEntries(questions.flatMap(({ id, result }) => (result ? [[id, result]] : []))),
    );
    const [checking, setChecking] = useState<number | null>(null);
    const finished = questions.every(({ id }) => results[id]);
    const score = questions.filter(({ id }) => results[id]?.correct).length;

    const check = async (id: number) => {
        setChecking(id);
        const response = await visit('post', api.learn.answer(lessonId, id), { selected: picks[id] }, { toastOnSuccess: false, onFinish: () => setChecking(null) });
        if (response.ok) {
            setResults((current) => ({ ...current, [id]: response.data as unknown as LessonQuizResult }));
        }
    };

    return (
        <Panel
            id="quiz-title"
            title="Check your understanding"
            description={`${questions.length} quick questions. Answer them all to complete this lesson. Each answer counts once.`}
        >
            <ol className="grid gap-8">
                {questions.map((question, number) => {
                    const result = results[question.id];
                    const picked = result?.selected ?? picks[question.id];

                    return (
                        <li key={question.id}>
                            <QuestionItem
                                question={question}
                                label={`Q${number + 1}`}
                                picked={picked}
                                checked={result && { correct: result.correct ? result.selected : null, explanation: result.explanation }}
                                onPick={(index) => checking !== question.id && setPicks((current) => ({ ...current, [question.id]: index }))}
                            />
                            {!result && (
                                <PixelButton size="sm" className="mt-3" onClick={() => void check(question.id)} disabled={picked === undefined || checking !== null}>
                                    {checking === question.id ? 'Checking' : 'Check answer'}
                                </PixelButton>
                            )}
                        </li>
                    );
                })}
            </ol>

            <div aria-live="polite" className="mt-8 border-t-2 border-[var(--line)] pt-6">
                {finished ? (
                    <div className="flex flex-wrap items-center gap-4">
                        <p className="l2-title mr-auto text-[1.25rem] font-extrabold">
                            {score} of {questions.length} correct
                        </p>
                        <Cta href={finish.href} prefetch={false} withArrow>
                            {finish.label}
                        </Cta>
                    </div>
                ) : (
                    <p className="text-[0.9375rem] text-l2-muted">
                        {questions.filter(({ id }) => results[id]).length} of {questions.length} answered
                    </p>
                )}
            </div>
        </Panel>
    );
}

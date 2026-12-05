/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { useState } from 'react';
import { Cta } from '@/components/atoms/cta';
import { Notice } from '@/components/atoms/notice';
import { PixelButton } from '@/components/atoms/pixel-button';
import { BlankItem } from '@/components/molecules/blank-item';
import { Panel } from '@/components/molecules/panel';
import { QuestionItem } from '@/components/molecules/question-item';
import { useVisit } from '@/hooks/use-visit';
import { api } from '@/lib/api/endpoints';
import { answerSheet, isAnswered } from '@/lib/learn/answers';
import { practice } from '@/routes';
import type { PracticeQuestion, PracticeResult } from '@/types/practice';
import type { Answers } from '@/types/pre-test';

interface PracticeQuizProps {
    setId: number;
    questions: PracticeQuestion[];
}

export function PracticeQuiz({ setId, questions }: PracticeQuizProps) {
    const visit = useVisit();
    const [answers, setAnswers] = useState<Answers>({});
    const [attemptId, setAttemptId] = useState<string | null>(null);
    const [result, setResult] = useState<PracticeResult | null>(null);
    const [processing, setProcessing] = useState(false);
    const complete = questions.every(({ id }) => isAnswered(answers[id]));

    const submit = async () => {
        const key = attemptId ?? crypto.randomUUID();
        setAttemptId(key);
        setProcessing(true);
        const response = await visit('post', api.practice.submit(setId), { attempt_id: key, answers: answerSheet(answers) }, { toastOnSuccess: false, onFinish: () => setProcessing(false) });
        if (response.ok) {
            setResult((response.data as unknown as { result: PracticeResult }).result);
        }
    };

    const retry = () => {
        setAnswers({});
        setAttemptId(null);
        setResult(null);
    };

    const answer = (id: number, value: number | string) => setAnswers((current) => ({ ...current, [id]: value }));

    return (
        <Panel id="quiz-title" title="Questions" description="Answer every question, then check them to see the right answer and why.">
            <ol className="grid gap-8">
                {questions.map((question, number) => {
                    const item = result?.items.find(({ id }) => id === question.id);
                    const value = answers[question.id];
                    const label = `Q${number + 1}`;

                    return (
                        <li key={question.id}>
                            {question.type === 'fill_blank' ? (
                                <BlankItem
                                    id={question.id}
                                    prompt={question.prompt}
                                    label={label}
                                    value={item ? (item.text ?? '') : typeof value === 'string' ? value : ''}
                                    onChange={(text) => answer(question.id, text)}
                                    checked={item}
                                />
                            ) : (
                                <QuestionItem
                                    question={question}
                                    label={label}
                                    picked={item ? (item.selected ?? undefined) : typeof value === 'number' ? value : undefined}
                                    checked={item && { correct: item.correct_index, explanation: item.explanation }}
                                    onPick={(index) => answer(question.id, index)}
                                />
                            )}
                        </li>
                    );
                })}
            </ol>

            {result?.transcript && (
                <Notice className="mt-8 max-w-[68ch]">
                    <span className="l2-pixel mr-2 text-l2-royal">Transcript</span>
                    {result.transcript}
                </Notice>
            )}

            <div aria-live="polite" className="mt-8 border-t-2 border-[var(--line)] pt-6">
                {result ? (
                    <div className="flex flex-wrap items-center gap-4">
                        <p className="l2-title mr-auto text-[1.25rem] font-extrabold">
                            {result.score} of {result.total} correct
                        </p>
                        <PixelButton variant="ghost" onClick={retry}>
                            Try again
                        </PixelButton>
                        <Cta href={practice()} withArrow>
                            Back to practice
                        </Cta>
                    </div>
                ) : (
                    <div className="flex flex-wrap items-center gap-4">
                        <PixelButton onClick={() => void submit()} disabled={!complete || processing}>
                            {processing ? 'Checking' : 'Check answers'}
                        </PixelButton>
                        {!complete && <p className="text-[0.9375rem] text-l2-muted">Answer every question to check.</p>}
                    </div>
                )}
            </div>
        </Panel>
    );
}

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { useState } from 'react';
import { AnswerOption } from '@/components/atoms/answer-option';
import { Cta } from '@/components/atoms/cta';
import { PixelButton } from '@/components/atoms/pixel-button';
import { Panel } from '@/components/molecules/panel';
import { useVisit } from '@/hooks/use-visit';
import { api } from '@/lib/api/endpoints';
import { answerLetter } from '@/lib/landing/answer-letter';
import { learn, learnMaterial } from '@/routes';
import type { Lesson, QuizResult } from '@/types/learn';

export function LessonQuiz({ id, level, quiz, next_id }: Pick<Lesson, 'id' | 'level' | 'quiz' | 'next_id'>) {
    const visit = useVisit();
    const [answers, setAnswers] = useState<Record<number, number>>({});
    const [result, setResult] = useState<QuizResult | null>(null);
    const [processing, setProcessing] = useState(false);
    const complete = quiz.every((question) => answers[question.id] !== undefined);
    const correct = (questionId: number) => result?.answers.find((answer) => answer.question_id === questionId)?.correct;

    const submit = async () => {
        setProcessing(true);
        const response = await visit('post', api.learn.quiz(id), { answers }, { toastOnSuccess: false, onFinish: () => setProcessing(false) });
        if (response.ok) {
            setResult(response.data as unknown as QuizResult);
        }
    };

    const retry = () => {
        setAnswers({});
        setResult(null);
    };

    return (
        <Panel id="quiz-title" title="Check your understanding" description={`${quiz.length} quick questions. Finish them to complete this lesson.`}>
            <ol className="grid gap-8">
                {quiz.map((question, number) => {
                    const answer = correct(question.id);

                    return (
                        <li key={question.id}>
                            <p id={`question-${question.id}`} className="font-semibold">
                                <span className="l2-pixel mr-2 text-l2-royal">Q{number + 1}</span>
                                {question.prompt}
                            </p>
                            <div role="group" aria-labelledby={`question-${question.id}`} className="mt-3 grid gap-2">
                                {question.options.map((option, index) => (
                                    <AnswerOption
                                        key={option}
                                        index={index}
                                        label={option}
                                        picked={answers[question.id] === index}
                                        state={answer === undefined ? 'idle' : index === answer ? 'right' : answers[question.id] === index ? 'wrong' : 'idle'}
                                        onPick={() => !result && setAnswers((current) => ({ ...current, [question.id]: index }))}
                                    />
                                ))}
                            </div>
                            {answer !== undefined && (
                                <p className="l2-pixel mt-2 text-l2-muted">{answers[question.id] === answer ? 'Correct' : `Answer: ${answerLetter(answer)}`}</p>
                            )}
                        </li>
                    );
                })}
            </ol>

            <div aria-live="polite" className="mt-8 border-t-2 border-[var(--line)] pt-6">
                {result ? (
                    <div className="flex flex-wrap items-center gap-4">
                        <p className="l2-title mr-auto text-[1.25rem] font-extrabold">
                            {result.score} of {result.total} correct
                        </p>
                        <PixelButton variant="ghost" onClick={retry}>
                            Try again
                        </PixelButton>
                        <Cta href={next_id ? learnMaterial(next_id) : learn(level)} withArrow>
                            {next_id ? 'Next lesson' : `Back to ${level} lessons`}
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

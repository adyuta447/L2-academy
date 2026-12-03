/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { useState } from 'react';
import { Cta } from '@/components/atoms/cta';
import { PixelButton } from '@/components/atoms/pixel-button';
import { Panel } from '@/components/molecules/panel';
import { QuestionItem } from '@/components/molecules/question-item';
import { useVisit } from '@/hooks/use-visit';
import type { DashboardAction } from '@/types/dashboard';
import type { QuizQuestion, QuizResult } from '@/types/learn';

interface QuizPanelProps {
    title: string;
    description: string;
    questions: QuizQuestion[];
    action: string;
    finish: DashboardAction;
}

export function QuizPanel({ title, description, questions, action, finish }: QuizPanelProps) {
    const visit = useVisit();
    const [answers, setAnswers] = useState<Record<number, number>>({});
    const [result, setResult] = useState<QuizResult | null>(null);
    const [processing, setProcessing] = useState(false);
    const complete = questions.every((question) => answers[question.id] !== undefined);

    const submit = async () => {
        setProcessing(true);
        const response = await visit('post', action, { answers }, { toastOnSuccess: false, onFinish: () => setProcessing(false) });
        if (response.ok) {
            setResult(response.data as unknown as QuizResult);
        }
    };

    const retry = () => {
        setAnswers({});
        setResult(null);
    };

    return (
        <Panel id="quiz-title" title={title} description={description}>
            <ol className="grid gap-8">
                {questions.map((question, number) => (
                    <li key={question.id}>
                        <QuestionItem
                            question={question}
                            label={`Q${number + 1}`}
                            picked={answers[question.id]}
                            checked={result?.answers.find((answer) => answer.question_id === question.id)}
                            onPick={(index) => setAnswers((current) => ({ ...current, [question.id]: index }))}
                        />
                    </li>
                ))}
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
                        <Cta href={finish.href} withArrow>
                            {finish.label}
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

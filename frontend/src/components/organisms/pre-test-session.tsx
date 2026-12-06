/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { useRouter } from 'next/navigation';
import { useState } from 'react';
import { Notice } from '@/components/atoms/notice';
import { flag, check } from '@/components/atoms/pixel-art';
import { Pixel } from '@/components/atoms/pixel';
import { PixelButton } from '@/components/atoms/pixel-button';
import { StatusTag } from '@/components/atoms/status-tag';
import { BlankItem } from '@/components/molecules/blank-item';
import { PageIntro } from '@/components/molecules/page-intro';
import { Panel } from '@/components/molecules/panel';
import { QuestionItem } from '@/components/molecules/question-item';
import { LessonArticle } from '@/components/organisms/lesson-article';
import { QuestionRunner } from '@/components/organisms/question-runner';
import { useUser } from '@/hooks/use-user';
import { useVisit } from '@/hooks/use-visit';
import { plural } from '@/lib/dashboard/format';
import { api } from '@/lib/api/endpoints';
import { clearDraft, readDraft, writeDraft } from '@/lib/draft';
import { answerSheet, isAnswered, paragraphs } from '@/lib/learn/answers';
import type { Answers, PreTest, PreTestResult } from '@/types/pre-test';

interface PreTestSessionProps {
    test: PreTest;
    onResult: (result: PreTestResult) => void;
}

interface Draft {
    attemptId: string;
    answers: Answers;
}

const rules = [
    'You can take the pre-test once, so answer it on your own and without notes.',
    'There is no timer. You can move between questions and change an answer until you finish.',
    'If a question is too hard, leave it open. That helps us find the right level for you.',
];

export function PreTestSession({ test, onResult }: PreTestSessionProps) {
    const router = useRouter();
    const visit = useVisit();
    const { id: userId } = useUser();
    const draftKey = `l2-pre-test-${userId}-${test.id}`;
    const [draft, setDraft] = useState<Draft | null>(null);
    const [stage, setStage] = useState<'working' | 'sending' | 'failed'>('working');

    const save = (next: Draft) => {
        setDraft(next);
        writeDraft(draftKey, next);
    };

    const start = () => {
        save(readDraft<Draft>(draftKey) ?? { attemptId: crypto.randomUUID(), answers: {} });
        window.scrollTo(0, 0);
    };

    const submit = async ({ attemptId, answers }: Draft) => {
        setStage('sending');
        const response = await visit('post', api.preTest.submit, { attempt_id: attemptId, set_id: test.id, answers: answerSheet(answers) }, { toastOnSuccess: false });
        if (response.ok) {
            clearDraft(draftKey);
            onResult(response.data as unknown as PreTestResult);
            window.scrollTo(0, 0);

            return;
        }
        setStage('failed');
        if (response.status === 409) {
            clearDraft(draftKey);
            router.refresh();
        }
    };

    if (!draft) {
        return (
            <>
                <PageIntro eyebrow="Pre-test" title="Find your level." lead="Answer a short test and we place you between A1 and C1. Your lessons start from that level.">
                    <div className="mt-4 flex flex-wrap gap-2">
                        <StatusTag tone="royal">{plural(test.questions.length, 'question')}</StatusTag>
                        <StatusTag tone="alice">No timer</StatusTag>
                    </div>
                </PageIntro>
                <Panel id="briefing-title" title="Before you start" description={test.audio_url ? 'Find a quiet place and use headphones. This test has audio.' : 'Find a quiet place and take your time.'}>
                    <ul className="grid gap-3 text-[0.9375rem]">
                        {rules.map((rule) => (
                            <li key={rule} className="flex max-w-[68ch] gap-3">
                                <Pixel sprite={check} style={{ width: 14, height: 14, marginTop: 4, flexShrink: 0 }} />
                                {rule}
                            </li>
                        ))}
                    </ul>
                    <PixelButton className="mt-8" onClick={start}>
                        Start pre-test
                    </PixelButton>
                </Panel>
            </>
        );
    }

    if (stage !== 'working') {
        return (
            <div aria-live="polite" className="grid justify-items-start gap-4">
                <h1 className="l2-title text-[length:var(--t-m)] font-extrabold">{stage === 'failed' ? 'Your answers were not sent.' : 'Finding your level.'}</h1>
                {stage === 'failed' && (
                    <>
                        <Notice>Your answers are still here. Check your connection, then send them again.</Notice>
                        <PixelButton onClick={() => void submit(draft)}>Send answers again</PixelButton>
                    </>
                )}
            </div>
        );
    }

    const answer = (questionId: number, value: number | string) => save({ ...draft, answers: { ...draft.answers, [questionId]: value } });

    return (
        <QuestionRunner
            sprite={flag}
            eyebrow="Pre-test"
            title={test.title}
            directions="Answer as many as you can. Your answers stay here if you leave this page and come back in the same tab."
            stimulus={(test.audio_url || test.passage) && <LessonArticle audio={test.audio_url} sections={test.passage ? [{ heading: 'Read this first', body: paragraphs(test.passage) }] : []} />}
            answered={test.questions.map(({ id }) => isAnswered(draft.answers[id]))}
            renderQuestion={(index, label) => {
                const question = test.questions[index];
                const value = draft.answers[question.id];

                return question.type === 'fill_blank' ? (
                    <BlankItem key={question.id} id={question.id} prompt={question.prompt} label={label} value={typeof value === 'string' ? value : ''} onChange={(text) => answer(question.id, text)} />
                ) : (
                    <QuestionItem key={question.id} question={question} label={label} picked={typeof value === 'number' ? value : undefined} onPick={(option) => answer(question.id, option)} />
                );
            }}
            finishLabel="Finish pre-test"
            finishTitle="Finish the pre-test?"
            finishNote="You cannot change your answers or take it again after this."
            onFinish={() => void submit(draft)}
        />
    );
}

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { useEffect, useState } from 'react';
import { CountdownTag } from '@/components/atoms/countdown-tag';
import { PixelButton } from '@/components/atoms/pixel-button';
import { ProgressBar } from '@/components/atoms/progress-bar';
import { SpriteTile } from '@/components/atoms/sprite-tile';
import { QuestionItem } from '@/components/molecules/question-item';
import { QuestionMedia } from '@/components/molecules/question-media';
import { QuestionNavigator } from '@/components/molecules/question-navigator';
import { LessonArticle } from '@/components/organisms/lesson-article';
import { Dialog, DialogClose, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog';
import { skills } from '@/lib/learn/skills';
import type { MockSection } from '@/types/mock-test';

interface MockTestSectionProps {
    section: MockSection;
    position: number;
    count: number;
    deadline: number;
    answers: Record<number, number>;
    onAnswer: (questionId: number, index: number) => void;
    onFinish: () => void;
}

export function MockTestSection({ section, position, count, deadline, answers, onAnswer, onFinish }: MockTestSectionProps) {
    const [current, setCurrent] = useState(0);
    const [remaining, setRemaining] = useState(section.minutes * 60);
    const [confirming, setConfirming] = useState(false);
    const question = section.questions[current];
    const answered = section.questions.map((item) => answers[item.id] !== undefined);
    const done = answered.filter(Boolean).length;
    const open = answered.length - done;
    const last = position === count;
    const finishLabel = last ? 'Finish and score' : 'Finish section';

    useEffect(() => {
        const tick = setInterval(() => {
            const left = Math.max(0, Math.ceil((deadline - Date.now()) / 1000));
            setRemaining(left);
            if (left === 0) {
                clearInterval(tick);
                onFinish();
            }
        }, 1000);

        return () => clearInterval(tick);
    }, [deadline, onFinish]);

    return (
        <div className="grid grid-cols-[minmax(0,1fr)] gap-5">
            <header className="notch-2 grid grid-cols-[minmax(0,1fr)] gap-3 bg-l2-alice p-4 sm:p-5">
                <div className="flex items-start gap-3 sm:gap-4">
                    <SpriteTile sprite={skills[section.skill].sprite} size="sm" className="sm:size-9 sm:p-1.5" />
                    <div className="min-w-0 flex-1">
                        <p className="l2-pixel text-l2-royal">
                            Section {position} of {count}
                        </p>
                        <h1 className="l2-title mt-1 text-[1.25rem] font-extrabold sm:text-[length:var(--t-m)]">{section.title}</h1>
                    </div>
                    <CountdownTag seconds={remaining} />
                </div>
                <p className="max-w-[68ch] text-[0.9375rem] text-l2-muted">{section.directions}</p>
                <div className="flex items-center gap-3">
                    <ProgressBar value={done / answered.length} className="flex-1 bg-white" />
                    <p className="l2-pixel shrink-0 text-l2-muted">
                        {done} of {answered.length} answered
                    </p>
                </div>
            </header>

            <div className="grid grid-cols-[minmax(0,1fr)] gap-5 lg:grid-cols-[minmax(0,1fr)_16rem] lg:items-start">
                <div className="grid grid-cols-[minmax(0,1fr)] gap-5">
                    {section.passage && <LessonArticle audio={null} sections={[section.passage]} />}
                    <section aria-label={`Question ${current + 1}`} className="notch-2 px-outline bg-white p-5 sm:p-8">
                        <QuestionItem key={question.id} question={question} label={`Question ${current + 1} of ${answered.length}`} picked={answers[question.id]} onPick={(index) => onAnswer(question.id, index)}>
                            <QuestionMedia audio={question.audio} transcript={question.transcript} />
                        </QuestionItem>
                        <div className="mt-8 flex flex-wrap items-center gap-3 border-t-2 border-[var(--line)] pt-6">
                            <PixelButton variant="ghost" disabled={current === 0} onClick={() => setCurrent((index) => index - 1)}>
                                Previous
                            </PixelButton>
                            {current < answered.length - 1 ? (
                                <PixelButton onClick={() => setCurrent((index) => index + 1)}>Next question</PixelButton>
                            ) : (
                                <PixelButton onClick={() => setConfirming(true)}>{finishLabel}</PixelButton>
                            )}
                        </div>
                    </section>
                </div>

                <aside aria-label="Section progress" className="notch-2 px-outline grid gap-4 bg-white p-4 lg:sticky lg:top-6">
                    <p className="l2-pixel text-l2-muted">Questions</p>
                    <QuestionNavigator answered={answered} current={current} onJump={setCurrent} />
                    <PixelButton variant="ghost" size="sm" onClick={() => setConfirming(true)}>
                        {finishLabel}
                    </PixelButton>
                </aside>
            </div>

            <Dialog open={confirming} onOpenChange={setConfirming}>
                <DialogContent className="l2 notch-2 border-0 shadow-[inset_0_0_0_2px_var(--ink),0_var(--px)_0_0_var(--ink)] sm:max-w-md">
                    <DialogTitle className="l2-title text-[length:var(--t-m)] font-extrabold">{last ? 'Finish the test?' : `Finish ${section.title}?`}</DialogTitle>
                    <DialogDescription className="text-[0.9375rem] text-l2-muted">
                        {open > 0 ? `${open} ${open === 1 ? 'question is' : 'questions are'} still unanswered. ` : 'Every question is answered. '}
                        {last ? 'Your answers are scored right away.' : 'You cannot come back to this section.'}
                    </DialogDescription>
                    <div className="mt-2 flex flex-wrap items-center gap-3">
                        <PixelButton
                            onClick={() => {
                                setConfirming(false);
                                onFinish();
                            }}
                        >
                            {finishLabel}
                        </PixelButton>
                        <DialogClose asChild>
                            <PixelButton variant="ghost">Keep working</PixelButton>
                        </DialogClose>
                    </div>
                </DialogContent>
            </Dialog>
        </div>
    );
}

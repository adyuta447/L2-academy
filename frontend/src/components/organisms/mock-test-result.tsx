/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { BackLink } from '@/components/atoms/back-link';
import { Cta } from '@/components/atoms/cta';
import { PixelButton } from '@/components/atoms/pixel-button';
import { ProgressBar } from '@/components/atoms/progress-bar';
import { PageIntro } from '@/components/molecules/page-intro';
import { Panel } from '@/components/molecules/panel';
import { QuestionItem } from '@/components/molecules/question-item';
import { QuestionMedia } from '@/components/molecules/question-media';
import { ScoreCard } from '@/components/molecules/score-card';
import { SectionRow } from '@/components/molecules/section-row';
import { skills } from '@/lib/learn/skills';
import { mockTest } from '@/routes';
import type { MockResult, MockTest } from '@/types/mock-test';

interface MockTestResultProps {
    test: MockTest;
    result: MockResult;
    answers: Record<number, number>;
    onRetry: () => void;
}

export function MockTestResult({ test, result, answers, onRetry }: MockTestResultProps) {
    return (
        <>
            <BackLink href={mockTest()}>All mock tests</BackLink>

            <PageIntro
                eyebrow={`${test.title} result`}
                title="Your estimated score."
                lead="This is a practice estimate on the TOEFL ITP scale of 310 to 677, not an official ETS score."
                aside={<ScoreCard label="Estimated score" score={result.score} note={`Around ${result.level} level.`} />}
            >
                <div className="mt-5 flex flex-wrap gap-3">
                    <Cta href={mockTest()} withArrow>
                        Back to mock tests
                    </Cta>
                    <PixelButton variant="ghost" onClick={onRetry}>
                        Take it again
                    </PixelButton>
                </div>
            </PageIntro>

            <Panel id="scores-title" title="Section scores" description="Each section is scaled on its own, then the three are combined into the total.">
                <ol className="grid gap-5">
                    {test.sections.map((section) => {
                        const score = result.sections.find((item) => item.id === section.id);

                        return (
                            score && (
                                <li key={section.id}>
                                    <SectionRow sprite={skills[section.skill].sprite} title={section.title} meta={`${score.correct} of ${score.total} correct`}>
                                        <p className="text-right">
                                            <span className="l2-pixel block text-l2-muted">Score</span>
                                            <span className="l2-display text-[1.5rem] tabular-nums">{score.scaled}</span>
                                        </p>
                                    </SectionRow>
                                    <ProgressBar value={score.correct / score.total} className="mt-3" />
                                </li>
                            )
                        );
                    })}
                </ol>
            </Panel>

            <Panel id="review-title" title="Review your answers" description="The right answer and the reason for it, question by question.">
                {test.sections.map((section) => (
                    <section key={section.id} aria-labelledby={`review-${section.id}`} className="mt-8 border-t-2 border-[var(--line)] pt-6 first:mt-0 first:border-t-0 first:pt-0">
                        <h3 id={`review-${section.id}`} className="l2-title text-[1.125rem] font-extrabold">
                            {section.title}
                        </h3>
                        <ol className="mt-4 grid gap-8">
                            {section.questions.map((question, index) => (
                                <li key={question.id}>
                                    <QuestionItem question={question} label={`Q${index + 1}`} picked={answers[question.id]} checked={result.answers.find((answer) => answer.question_id === question.id)}>
                                        <QuestionMedia audio={question.audio} transcript={question.transcript} showTranscript />
                                    </QuestionItem>
                                </li>
                            ))}
                        </ol>
                    </section>
                ))}
            </Panel>
        </>
    );
}

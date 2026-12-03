/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { BackLink } from '@/components/atoms/back-link';
import { Pixel } from '@/components/atoms/pixel';
import { check } from '@/components/atoms/pixel-art';
import { PixelButton } from '@/components/atoms/pixel-button';
import { StatusTag } from '@/components/atoms/status-tag';
import { PageIntro } from '@/components/molecules/page-intro';
import { Panel } from '@/components/molecules/panel';
import { SectionRow } from '@/components/molecules/section-row';
import { skills } from '@/lib/learn/skills';
import { mockTest } from '@/routes';
import type { MockTest } from '@/types/mock-test';

const rules = [
    'Each section has its own timer. When it reaches zero, the section closes and the next one starts.',
    'You can move between questions inside a section, but a finished section cannot be reopened.',
    'Leaving or reloading the page ends the attempt, so keep this tab open until you see your score.',
];

export function MockTestBriefing({ test, onStart }: { test: MockTest; onStart: () => void }) {
    const questions = test.sections.reduce((sum, section) => sum + section.questions.length, 0);
    const minutes = test.sections.reduce((sum, section) => sum + section.minutes, 0);

    return (
        <>
            <BackLink href={mockTest()}>All mock tests</BackLink>

            <PageIntro eyebrow="TOEFL ITP mock test" title={`${test.title}.`} lead="Every section runs on its own clock. The score at the end is a practice estimate on the TOEFL ITP scale.">
                <div className="mt-4 flex flex-wrap gap-2">
                    <StatusTag tone="royal">{test.sections.length} sections</StatusTag>
                    <StatusTag tone="alice">{questions} questions</StatusTag>
                    <StatusTag tone="alice">{minutes} min</StatusTag>
                    {test.last_score !== null && <StatusTag tone="turquoise">Last score {test.last_score}</StatusTag>}
                </div>
            </PageIntro>

            <Panel id="briefing-title" title="Before you start" description="Find a quiet place, and use headphones for the listening section.">
                <ol className="grid gap-3">
                    {test.sections.map((section, index) => (
                        <li key={section.id}>
                            <SectionRow sprite={skills[section.skill].sprite} title={`${index + 1}. ${section.title}`} meta={`${section.questions.length} questions, ${section.minutes} min`} />
                        </li>
                    ))}
                </ol>
                <ul className="mt-6 grid gap-3 border-t-2 border-[var(--line)] pt-6 text-[0.9375rem]">
                    {rules.map((rule) => (
                        <li key={rule} className="flex max-w-[68ch] gap-3">
                            <Pixel sprite={check} style={{ width: 14, height: 14, marginTop: 4, flexShrink: 0 }} />
                            {rule}
                        </li>
                    ))}
                </ul>
                <PixelButton className="mt-8" onClick={onStart}>
                    Start mock test
                </PixelButton>
            </Panel>
        </>
    );
}

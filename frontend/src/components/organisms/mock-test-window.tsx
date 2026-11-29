'use client';

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { AnswerOption } from '@/components/atoms/answer-option';
import { Pixel } from '@/components/atoms/pixel';
import { book, headphones, pencil } from '@/components/atoms/pixel-art';
import { ListeningStimulus } from '@/components/molecules/listening-stimulus';
import { ReadingStimulus } from '@/components/molecules/reading-stimulus';
import { WritingStimulus } from '@/components/molecules/writing-stimulus';
import { useMockTest } from '@/hooks/use-mock-test';

const icons = { Listening: headphones, Reading: book, Writing: pencil } as const;

interface MockTestWindowProps {
    sections: {
        name: string;
        label: string;
        prompt: string;
        answer: number;
        explanation: string;
        options?: string[];
        passage?: string;
        highlight?: string;
        parts?: string[];
    }[];
    idPrefix?: string;
}

export function MockTestWindow({ sections, idPrefix = 'mock' }: MockTestWindowProps) {
    const { active, picked, switched, options, isRight, stateOf, select, onTabKey, pick } = useMockTest({ sections, idPrefix });
    const section = sections[active];

    return (
        <div data-reveal="pixel" className="notch-2 bg-white text-l2-indigo" style={{ boxShadow: '0 calc(var(--px) * 2) 0 0 var(--purple)' }}>
            <div className="flex items-center justify-between border-b-2 border-l2-indigo px-5 py-4">
                <span className="l2-pixel">
                    Mock test · Section {active + 1} of {sections.length}
                </span>
                <span data-timer aria-hidden="true" className="l2-pixel notch bg-l2-purple px-2 py-1 text-white tabular-nums">
                    34:12
                </span>
            </div>
            <div role="tablist" aria-label="Mock test sections" className="flex border-b-2 border-l2-indigo">
                {sections.map(({ name }, i) => (
                    <button
                        key={name}
                        id={`${idPrefix}-tab-${i}`}
                        type="button"
                        role="tab"
                        aria-selected={i === active}
                        aria-controls={`${idPrefix}-panel`}
                        tabIndex={i === active ? 0 : -1}
                        onClick={() => select(i)}
                        onKeyDown={onTabKey}
                        className="l2-mock-tab l2-title flex-1 py-3 text-center text-[0.9375rem]"
                    >
                        {name}
                    </button>
                ))}
            </div>

            <div key={active} id={`${idPrefix}-panel`} role="tabpanel" aria-labelledby={`${idPrefix}-tab-${active}`} className={`p-5 sm:p-6 ${switched ? 'l2-in-pixel [--d:0s]' : ''}`}>
                <div className="flex items-center gap-4">
                    <span className="notch grid size-16 shrink-0 place-items-center bg-l2-alice" aria-hidden="true">
                        <Pixel sprite={icons[section.name as keyof typeof icons]} style={{ width: 36, height: 30 }} />
                    </span>
                    <div className="flex-1">
                        <p className="l2-pixel">{section.label}</p>
                        {section.name === 'Listening' && <ListeningStimulus />}
                    </div>
                </div>

                {section.passage && section.highlight && <ReadingStimulus passage={section.passage} highlight={section.highlight} />}
                {section.parts && <WritingStimulus parts={section.parts} picked={picked} />}

                <p id={`${idPrefix}-prompt`} className="mt-5 font-medium">
                    {section.prompt}
                </p>
                <div role="group" aria-labelledby={`${idPrefix}-prompt`} className="mt-3 space-y-2">
                    {options.map((option, i) => (
                        <AnswerOption key={option} index={i} label={option} picked={picked === i} state={stateOf(i)} onPick={() => pick(i)} />
                    ))}
                </div>

                <p aria-live="polite" className="mt-4 min-h-[2.75rem] text-sm">
                    {picked !== null && (
                        <span key={picked} className="l2-in-pop notch block bg-l2-alice px-3 py-2">
                            <strong className="font-semibold">{isRight ? 'Correct.' : 'Not quite.'}</strong> {section.explanation}
                        </span>
                    )}
                </p>

                <div className="mt-3 flex flex-wrap gap-2" aria-hidden="true">
                    {(section.name === 'Listening' ? ['Transcript', 'Explanation', 'Export PDF'] : ['Explanation', 'Export PDF']).map((chip) => (
                        <span key={chip} className="l2-pixel notch border-2 border-l2-indigo px-2 py-1">
                            {chip}
                        </span>
                    ))}
                </div>
            </div>
        </div>
    );
}

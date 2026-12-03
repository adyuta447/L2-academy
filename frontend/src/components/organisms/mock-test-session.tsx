/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { useEffect, useState } from 'react';
import { Notice } from '@/components/atoms/notice';
import { PixelButton } from '@/components/atoms/pixel-button';
import { MockTestBriefing } from '@/components/organisms/mock-test-briefing';
import { MockTestResult } from '@/components/organisms/mock-test-result';
import { MockTestSection } from '@/components/organisms/mock-test-section';
import { useVisit } from '@/hooks/use-visit';
import { api } from '@/lib/api/endpoints';
import type { MockResult, MockTest } from '@/types/mock-test';

type Stage = 'briefing' | 'section' | 'scoring' | 'failed' | 'result';

export function MockTestSession({ test }: { test: MockTest }) {
    const visit = useVisit();
    const [stage, setStage] = useState<Stage>('briefing');
    const [sectionIndex, setSectionIndex] = useState(0);
    const [deadline, setDeadline] = useState(0);
    const [answers, setAnswers] = useState<Record<number, number>>({});
    const [result, setResult] = useState<MockResult | null>(null);

    useEffect(() => {
        if (stage !== 'section' && stage !== 'scoring') {
            return;
        }
        const warn = (event: BeforeUnloadEvent) => event.preventDefault();
        window.addEventListener('beforeunload', warn);

        return () => window.removeEventListener('beforeunload', warn);
    }, [stage]);

    const openSection = (index: number) => {
        setSectionIndex(index);
        setDeadline(Date.now() + test.sections[index].minutes * 60_000);
        setStage('section');
        window.scrollTo(0, 0);
    };

    const submit = async () => {
        setStage('scoring');
        const response = await visit('post', api.mockTests.submit(test.id), { answers }, { toastOnSuccess: false });
        if (response.ok) {
            setResult(response.data as unknown as MockResult);
            setStage('result');
            window.scrollTo(0, 0);
        } else {
            setStage('failed');
        }
    };

    const finishSection = () => (sectionIndex + 1 < test.sections.length ? openSection(sectionIndex + 1) : void submit());

    const retry = () => {
        setAnswers({});
        setResult(null);
        setStage('briefing');
        window.scrollTo(0, 0);
    };

    if (stage === 'briefing') {
        return <MockTestBriefing test={test} onStart={() => openSection(0)} />;
    }
    if (stage === 'section') {
        return (
            <MockTestSection
                key={test.sections[sectionIndex].id}
                section={test.sections[sectionIndex]}
                position={sectionIndex + 1}
                count={test.sections.length}
                deadline={deadline}
                answers={answers}
                onAnswer={(questionId, index) => setAnswers((current) => ({ ...current, [questionId]: index }))}
                onFinish={finishSection}
            />
        );
    }
    if (stage === 'result' && result) {
        return <MockTestResult test={test} result={result} answers={answers} onRetry={retry} />;
    }

    return (
        <div aria-live="polite" className="grid justify-items-start gap-4">
            <h1 className="l2-title text-[length:var(--t-m)] font-extrabold">{stage === 'failed' ? 'Your answers were not sent.' : 'Scoring your answers.'}</h1>
            {stage === 'failed' && (
                <>
                    <Notice>Your answers are still here. Check your connection, then send them again.</Notice>
                    <PixelButton onClick={() => void submit()}>Send answers again</PixelButton>
                </>
            )}
        </div>
    );
}

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { useEffect, useState } from 'react';
import { CountdownTag } from '@/components/atoms/countdown-tag';
import { QuestionItem } from '@/components/molecules/question-item';
import { QuestionMedia } from '@/components/molecules/question-media';
import { LessonArticle } from '@/components/organisms/lesson-article';
import { QuestionRunner } from '@/components/organisms/question-runner';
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
    const [remaining, setRemaining] = useState(section.minutes * 60);
    const last = position === count;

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
        <QuestionRunner
            sprite={skills[section.skill].sprite}
            eyebrow={`Section ${position} of ${count}`}
            title={section.title}
            directions={section.directions}
            timer={<CountdownTag seconds={remaining} />}
            stimulus={section.passage && <LessonArticle audio={null} sections={[section.passage]} />}
            answered={section.questions.map((item) => answers[item.id] !== undefined)}
            renderQuestion={(index, label) => {
                const question = section.questions[index];

                return (
                    <QuestionItem key={question.id} question={question} label={label} picked={answers[question.id]} onPick={(option) => onAnswer(question.id, option)}>
                        <QuestionMedia audio={question.audio} transcript={question.transcript} />
                    </QuestionItem>
                );
            }}
            finishLabel={last ? 'Finish and score' : 'Finish section'}
            finishTitle={last ? 'Finish the test?' : `Finish ${section.title}?`}
            finishNote={last ? 'Your answers are scored right away.' : 'You cannot come back to this section.'}
            onFinish={onFinish}
        />
    );
}

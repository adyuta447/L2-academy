/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { useState } from 'react';
import { PixelButton } from '@/components/atoms/pixel-button';
import { QuestionEditor } from '@/components/organisms/question-editor';
import { blankQuestion } from '@/lib/admin/content';
import type { AdminQuestion, QuestionType } from '@/types/admin';

interface QuestionListEditorProps {
    name: string;
    questions: AdminQuestion[];
    types: QuestionType[];
    fixed?: boolean;
    withAudio?: boolean;
    optional?: boolean;
    errors: Record<string, string>;
}

export function QuestionListEditor({ name, questions, types, fixed = false, withAudio = false, optional = false, errors }: QuestionListEditorProps) {
    const [items, setItems] = useState(() => questions.map((question, key) => ({ key, question })));
    const add = () => setItems((list) => [...list, { key: Math.max(-1, ...list.map((item) => item.key)) + 1, question: blankQuestion() }]);
    const remove = (key: number) => setItems((list) => list.filter((item) => item.key !== key));

    return (
        <div className="grid gap-4">
            {items.map((item, index) => (
                <QuestionEditor
                    key={item.key}
                    name={`${name}[${index}]`}
                    number={index + 1}
                    question={item.question}
                    types={types}
                    withAudio={withAudio}
                    optional={optional}
                    errors={errors}
                    onRemove={fixed || items.length === 1 ? undefined : () => remove(item.key)}
                />
            ))}
            {!fixed && (
                <PixelButton variant="ghost" onClick={add} className="justify-self-start">
                    Add question
                </PixelButton>
            )}
        </div>
    );
}

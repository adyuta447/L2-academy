/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { Form } from '@/components/form';
import { CheckboxField } from '@/components/molecules/checkbox-field';
import { EditorActions } from '@/components/molecules/editor-actions';
import { FormField } from '@/components/molecules/form-field';
import { Panel } from '@/components/molecules/panel';
import { QuestionListEditor } from '@/components/organisms/question-list-editor';
import { contentPayload } from '@/lib/admin/content';
import { api } from '@/lib/api/endpoints';
import { adminMockTests } from '@/routes';
import type { AdminMockTest } from '@/types/admin';

export function MockTestForm({ test }: { test: AdminMockTest }) {
    const creating = test.id === null;

    return (
        <Form action={creating ? api.admin.mockTests : api.admin.mockTest(test.id!)} method={creating ? 'post' : 'put'} transform={contentPayload} className="grid gap-6">
            {({ processing, errors }) => (
                <>
                    <Panel id="mock-details" title="1. Details" description="A mock test has three timed sections, taken in this order.">
                        <FormField label="Title" name="title" defaultValue={test.title} error={errors.title} required />
                        <CheckboxField label="Published" name="published" defaultChecked={test.published} hint="Learners only see published mock tests." className="mt-6" />
                    </Panel>

                    {test.sections.map((section, index) => {
                        const name = `sections[${index}]`;
                        const error = (field: string) => errors[`sections.${index}.${field}`];

                        return (
                            <Panel key={section.title} id={`mock-section-${index}`} title={`${index + 2}. ${section.title}`} description="The timer starts when the learner opens the section and moves on by itself when it runs out.">
                                <input type="hidden" name={`${name}[title]`} value={section.title} />
                                <input type="hidden" name={`${name}[skill]`} value={section.skill} />
                                <div className="grid gap-5">
                                    <FormField label="Time limit in minutes" id={`${name}-minutes`} name={`${name}[minutes]`} type="number" min={1} defaultValue={section.minutes} error={error('minutes')} required className="sm:max-w-xs" />
                                    <FormField label="Directions" id={`${name}-directions`} name={`${name}[directions]`} multiline defaultValue={section.directions} error={error('directions')} />
                                    {section.skill === 'reading' && <FormField label="Reading text" id={`${name}-passage`} name={`${name}[passage]`} multiline rows={8} defaultValue={section.passage} error={error('passage')} hint="Start a section with ## and its heading. Leave an empty line between paragraphs." />}
                                    <QuestionListEditor name={`${name}[questions]`} questions={section.questions} types={section.skill === 'writing' ? ['choice', 'blank'] : ['choice']} withAudio={section.skill === 'listening'} errors={errors} />
                                </div>
                            </Panel>
                        );
                    })}

                    <EditorActions creating={creating} noun="mock test" processing={processing} cancelHref={adminMockTests()} />
                </>
            )}
        </Form>
    );
}

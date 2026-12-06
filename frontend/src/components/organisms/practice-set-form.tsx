/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { useRouter } from 'next/navigation';
import { useState } from 'react';
import type { FormEvent } from 'react';
import { toast } from 'sonner';
import { collect } from '@/components/form';
import InputError from '@/components/input-error';
import { AudioPlayer } from '@/components/molecules/audio-player';
import { CheckboxField } from '@/components/molecules/checkbox-field';
import { EditorActions } from '@/components/molecules/editor-actions';
import { FileField } from '@/components/molecules/file-field';
import { FormField } from '@/components/molecules/form-field';
import { Panel } from '@/components/molecules/panel';
import { SelectField } from '@/components/molecules/select-field';
import { QuestionListEditor } from '@/components/organisms/question-list-editor';
import { blankQuestion, contentPayload } from '@/lib/admin/content';
import { audioTypes, hasAudio, hasQuestions, maxAudioBytes, questionTypesFor, questionsPayload, ruleLevels, rulesPayload, toQuestions } from '@/lib/admin/practice';
import { api } from '@/lib/api/endpoints';
import { apiRequest } from '@/lib/api/request';
import type { ApiResult } from '@/lib/api/request';
import { adminCategories } from '@/lib/practice/categories';
import { adminPractice } from '@/routes';
import type { AdminPracticeSetData, AdminPracticeSetView, AdminQuestion, PracticeSkill } from '@/types/admin';
import type { CefrLevel } from '@/types/dashboard';

interface PracticeSetFormProps {
    data: AdminPracticeSetData | null;
    skill?: PracticeSkill;
}

type Values = { title: string; skill: PracticeSkill; passage?: string; transcript?: string; rules?: Partial<Record<CefrLevel, number>>; questions?: AdminQuestion[]; published: boolean };

class Rejected extends Error {}

const passageLabels: Record<PracticeSkill, [string, string]> = {
    listening: ['Instructions', 'Optional. Shown above the audio.'],
    reading: ['Reading passage', 'Needed before publishing. Leave an empty line between paragraphs.'],
    structure: ['Instructions', 'Optional.'],
    written_expression: ['Writing prompt', 'Needed before publishing. Learners write an answer to it, and it is not scored.'],
    speaking: ['Prompt', 'Optional. Speaking sets have no questions yet.'],
    pretest: ['Reading text or instructions', 'Optional. Shown above the questions.'],
};

const skillOptions = Object.entries(adminCategories).map(([value, group]) => ({ value: value as PracticeSkill, label: group.label }));

export function PracticeSetForm({ data, skill: initialSkill = 'reading' }: PracticeSetFormProps) {
    const router = useRouter();
    const [id, setId] = useState(data?.set.id ?? null);
    const [skill, setSkill] = useState(data?.set.skill ?? initialSkill);
    const [audioUrl, setAudioUrl] = useState(data?.set.audio_url ?? null);
    const [file, setFile] = useState<File | null>(null);
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [busy, setBusy] = useState(false);
    const questions = data && data.questions.length > 0 ? toQuestions(data.questions) : [blankQuestion()];
    const rules = Object.fromEntries(data?.set.level_rules.map((rule) => [rule.level, rule.min_percent]) ?? []);
    const [passageLabel, passageHint] = passageLabels[skill];

    const check = <T,>(result: ApiResult<T>): ApiResult<T>['data'] => {
        if (result.ok) {
            return result.data;
        }
        setErrors(result.errors);
        throw new Rejected(result.status === 422 ? 'Check the fields marked in red.' : (result.data.message ?? 'Something went wrong. Please try again.'));
    };

    const submit = async (event: FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        const values = contentPayload(collect(event.currentTarget)) as unknown as Values;
        const details = { skill, title: values.title, passage: values.passage ?? '', transcript: values.transcript ?? '', level_rules: rulesPayload(skill, values.rules) };
        let current = id;

        setErrors({});
        setBusy(true);

        try {
            if (file && (!audioTypes.split(',').includes(file.type) || file.size > maxAudioBytes)) {
                setErrors({ audio: 'Choose an MP3, WAV or OGG file of 20 MB or less.' });
                throw new Rejected('Check the fields marked in red.');
            }

            if (current === null) {
                current = check(await apiRequest<{ set: AdminPracticeSetView }>('post', api.admin.practiceSets, { ...details, active: false })).set.id;
                setId(current);
            } else {
                check(await apiRequest('put', api.admin.practiceSet(current), { ...details, active: false }));
            }
            if (hasQuestions(skill)) {
                check(await apiRequest('put', api.admin.practiceQuestions(current), { questions: questionsPayload(values.questions) }));
            }
            if (file && hasAudio(skill)) {
                const body = new FormData();
                body.append('audio', file);
                const uploaded = check(await apiRequest<{ set: AdminPracticeSetView }>('post', api.admin.practiceAudio(current), body));
                setAudioUrl(uploaded.set.audio_url && `${uploaded.set.audio_url}?v=${Date.now()}`);
                setFile(null);
            }
            if (values.published) {
                check(await apiRequest('put', api.admin.practiceSet(current), { ...details, active: true }));
            }

            toast.success(values.published ? 'Set published.' : 'Draft saved.');
            router.push(adminPractice());
            router.refresh();
        } catch (error) {
            const message = error instanceof Rejected ? error.message : 'The server could not be reached. Please try again.';
            toast.error(current !== null ? `The draft is saved, but not everything went through. ${message}` : message);
        } finally {
            setBusy(false);
        }
    };

    return (
        <form onSubmit={submit} className="grid gap-6">
            <fieldset disabled={busy} className="contents">
                <Panel id="practice-details" title="1. Details" description="Learners find the set under its part of the test. The part cannot change after the first save.">
                    <div className="grid gap-5 sm:grid-cols-2">
                        <FormField label="Title" name="title" defaultValue={data?.set.title} error={errors.title} required maxLength={255} className="sm:col-span-2" />
                        <SelectField label="Part" name="skill" value={skill} disabled={id !== null} onChange={(event) => setSkill(event.target.value as PracticeSkill)} options={skillOptions} error={errors.skill} hint={skill === 'pretest' ? 'Publishing a placement test takes the previous one down.' : undefined} />
                    </div>
                    <FormField label={passageLabel} name="passage" multiline rows={skill === 'reading' ? 10 : 4} defaultValue={data?.set.passage ?? ''} error={errors.passage} maxLength={20000} hint={passageHint} className="mt-5" />
                </Panel>

                {hasAudio(skill) && (
                    <Panel id="practice-audio" title="2. Audio" description={skill === 'listening' ? 'One recording for the whole set. Learners can replay it as often as they need.' : 'Optional. One recording for the whole test.'}>
                        <div className="grid gap-5">
                            {audioUrl && <AudioPlayer key={audioUrl} src={audioUrl} label="Current audio" />}
                            <FileField key={audioUrl} id="practice-audio-file" label={audioUrl ? 'Replace the audio' : 'Audio file'} accept={audioTypes} onChange={(event) => setFile(event.target.files?.[0] ?? null)} error={errors.audio} hint="MP3, WAV or OGG, up to 20 MB." />
                            <FormField label="Transcript" name="transcript" multiline rows={6} defaultValue={data?.set.transcript ?? ''} error={errors.transcript} maxLength={20000} hint={skill === 'listening' ? 'Needed before publishing. Learners see it after they check their answers.' : 'Optional. Learners never see it.'} />
                        </div>
                    </Panel>
                )}

                {hasQuestions(skill) && (
                    <Panel id="practice-questions" title="3. Questions" description={skill === 'listening' || skill === 'reading' ? 'Multiple choice only. Each question needs its answer and an explanation.' : 'Multiple choice or fill in the blank. Each question needs its answer and an explanation.'}>
                        <QuestionListEditor key={skill} name="questions" questions={questions} types={[...questionTypesFor(skill)]} optional errors={errors} />
                        <InputError message={errors.questions} className="mt-4" />
                    </Panel>
                )}

                {skill === 'pretest' && (
                    <Panel id="practice-rules" title="4. Level mapping" description="The lowest score, in percent, for each level. Below A2 is A1. With A2 at 25 and B1 at 50, a learner who scores 40 percent starts at A2.">
                        <div className="grid grid-cols-2 gap-4 sm:grid-cols-4">
                            {ruleLevels.map((level) => (
                                <FormField key={level} label={level} id={`rule-${level}`} name={`rules[${level}]`} type="number" min={1} max={100} required defaultValue={rules[level]} />
                            ))}
                        </div>
                        <InputError message={errors.level_rules} className="mt-4" />
                    </Panel>
                )}

                <Panel id="practice-publish" title="Publish" description="Once published, the content of a set is fixed so past results stay true to it. To change it later, duplicate it.">
                    <CheckboxField label="Publish now" name="published" hint="Learners only see published sets." />
                    <InputError message={errors.active} className="mt-3" />
                </Panel>

                <EditorActions creating={id === null} noun="draft" processing={busy} cancelHref={adminPractice()} />
            </fieldset>
        </form>
    );
}

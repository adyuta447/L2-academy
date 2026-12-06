/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { useRouter } from 'next/navigation';
import { useState } from 'react';
import type { FormEvent } from 'react';
import { toast } from 'sonner';
import { collect } from '@/components/form';
import InputError from '@/components/input-error';
import { CheckboxField } from '@/components/molecules/checkbox-field';
import { EditorActions } from '@/components/molecules/editor-actions';
import { FileField } from '@/components/molecules/file-field';
import { FormField } from '@/components/molecules/form-field';
import { Panel } from '@/components/molecules/panel';
import { SelectField } from '@/components/molecules/select-field';
import { QuestionListEditor } from '@/components/organisms/question-list-editor';
import { contentPayload, levelOptions, skillOptions } from '@/lib/admin/content';
import { isBlankQuiz, nextPosition, quizPayload } from '@/lib/admin/materials';
import { checkVideo, videoTypes } from '@/lib/admin/video';
import { apiSrc } from '@/lib/api/base';
import { api } from '@/lib/api/endpoints';
import { apiRequest } from '@/lib/api/request';
import type { ApiResult } from '@/lib/api/request';
import { adminMaterials } from '@/routes';
import type { AdminLesson, AdminMaterial } from '@/types/admin';
import type { CefrLevel, Skill } from '@/types/dashboard';

interface LessonFormProps {
    lesson: AdminLesson;
    taken?: Pick<AdminMaterial, 'level' | 'skill' | 'position'>[];
}

type Values = Pick<AdminLesson, 'title' | 'level' | 'skill' | 'position' | 'intro' | 'published'> & { questions: AdminLesson['quiz'] };

class Rejected extends Error {}

export function LessonForm({ lesson, taken = [] }: LessonFormProps) {
    const router = useRouter();
    const [id, setId] = useState(lesson.id);
    const [level, setLevel] = useState(lesson.level);
    const [skill, setSkill] = useState(lesson.skill);
    const [videoUrl, setVideoUrl] = useState(lesson.video_url);
    const [minutes, setMinutes] = useState(lesson.minutes);
    const [file, setFile] = useState<File | null>(null);
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [busy, setBusy] = useState<'saving' | 'uploading' | null>(null);
    const [hadQuiz, setHadQuiz] = useState(!isBlankQuiz(quizPayload(lesson.quiz)));
    const suggested = lesson.id === null ? nextPosition(taken, level, skill) : lesson.position;

    const check = <T,>(result: ApiResult<T>): ApiResult<T>['data'] => {
        if (result.ok) {
            return result.data;
        }
        setErrors(result.errors);
        if (result.data.redirect) {
            router.push(result.data.redirect);
        }
        throw new Rejected(result.status === 422 ? 'Check the fields marked in red.' : (result.data.message ?? 'Something went wrong. Please try again.'));
    };

    const submit = async (event: FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        const { questions, ...details } = contentPayload(collect(event.currentTarget)) as unknown as Values;
        const quiz = quizPayload(questions);
        let current = id;
        let length = minutes;

        setErrors({});
        setBusy('saving');

        try {
            const video = file && (await checkVideo(file));
            if (video && 'problem' in video) {
                setErrors({ video: video.problem });
                throw new Rejected('Check the fields marked in red.');
            }

            if (current === null) {
                const created = check(await apiRequest<{ material: AdminMaterial }>('post', api.admin.materials, { ...details, published: false }));
                current = created.material.id;
                setId(current);
            }
            if (hadQuiz || !isBlankQuiz(quiz)) {
                check(await apiRequest('put', api.admin.materialQuiz(current), { questions: quiz }));
                setHadQuiz(true);
            }
            if (file && video) {
                setBusy('uploading');
                check(await apiRequest('get', api.admin.material(current)));
                const body = new FormData();
                body.append('video', file);
                const uploaded = check(await apiRequest<{ material: AdminMaterial }>('post', api.admin.materialVideo(current, video.seconds), body));
                length = uploaded.material.minutes;
                setMinutes(length);
                setVideoUrl(uploaded.material.video_url && `${uploaded.material.video_url}?v=${Date.now()}`);
                setFile(null);
                setBusy('saving');
            }
            const saved = check(await apiRequest('put', api.admin.material(current), { ...details, minutes: length }));

            toast.success(saved.message ?? (details.published ? 'Lesson saved and published.' : 'Draft saved.'));
            router.push(adminMaterials(details.level));
            router.refresh();
        } catch (error) {
            const message = error instanceof Rejected ? error.message : 'The server could not be reached. Please try again.';
            toast.error(current !== null && id === null ? `The draft is saved, but not everything went through. ${message}` : message);
        } finally {
            setBusy(null);
        }
    };

    return (
        <form onSubmit={submit} className="grid gap-6">
            <fieldset disabled={busy !== null} className="contents">
                <Panel id="lesson-details" title="1. Details" description="Lessons open one by one inside each level and skill, in the order you set here.">
                    <div className="grid gap-5 sm:grid-cols-2">
                        <FormField label="Title" name="title" defaultValue={lesson.title} error={errors.title} required maxLength={255} className="sm:col-span-2" />
                        <SelectField label="Level" name="level" value={level} onChange={(event) => setLevel(event.target.value as CefrLevel)} options={levelOptions} error={errors.level} />
                        <SelectField label="Skill" name="skill" value={skill} onChange={(event) => setSkill(event.target.value as Skill)} options={skillOptions.filter((option) => option.value !== 'speaking' || lesson.skill === 'speaking')} error={errors.skill} />
                        <FormField key={suggested} label="Order" name="position" type="number" min={1} max={1000} required defaultValue={suggested} error={errors.position} hint="1 opens first in this level and skill. Each number can be used once." />
                    </div>
                    <FormField label="Summary" name="intro" multiline defaultValue={lesson.intro} error={errors.intro} maxLength={5000} hint="One or two sentences shown at the top of the lesson." className="mt-5" />
                </Panel>

                <Panel id="lesson-material" title="2. Video" description="Learners watch this before they take the quiz.">
                    <div className="grid gap-5">
                        {videoUrl && <video key={videoUrl} src={apiSrc(videoUrl)} controls preload="metadata" aria-label="Current lesson video" className="aspect-video w-full bg-l2-indigo" />}
                        <FileField
                            key={videoUrl}
                            id="lesson-video"
                            label={videoUrl ? 'Replace the video' : 'Video file'}
                            accept={videoTypes}
                            onChange={(event) => setFile(event.target.files?.[0] ?? null)}
                            error={errors.video ?? errors.duration_seconds}
                            hint="MP4 or WebM, up to 200 MB."
                        />
                        <p role="status" className="text-[0.9375rem] font-semibold empty:hidden">
                            {busy === 'uploading' ? 'Uploading the video. Keep this page open.' : ''}
                        </p>
                    </div>
                </Panel>

                <Panel id="lesson-quiz" title="3. Quiz" description="Three short questions close every lesson. Each one needs a question, at least two options and an explanation. You can leave all three empty while this is a draft.">
                    <QuestionListEditor name="questions" questions={lesson.quiz} types={['choice']} fixed optional errors={errors} />
                    <InputError message={errors.questions} className="mt-4" />
                </Panel>

                <Panel id="lesson-publish" title="4. Publish" description="A lesson can go live once it has a video and three complete questions.">
                    <CheckboxField label="Published" name="published" defaultChecked={lesson.published} hint="Learners only see published lessons." />
                    <InputError message={errors.published} className="mt-3" />
                </Panel>

                <EditorActions creating={id === null} noun="lesson" processing={busy !== null} cancelHref={adminMaterials(lesson.level)} />
            </fieldset>
        </form>
    );
}

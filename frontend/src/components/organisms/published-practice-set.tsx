/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { useRouter } from 'next/navigation';
import { useState } from 'react';
import { toast } from 'sonner';
import { Notice } from '@/components/atoms/notice';
import { PixelButton } from '@/components/atoms/pixel-button';
import { AudioPlayer } from '@/components/molecules/audio-player';
import { Panel } from '@/components/molecules/panel';
import { plural } from '@/lib/dashboard/format';
import { api } from '@/lib/api/endpoints';
import { apiRequest } from '@/lib/api/request';
import { adminCategories } from '@/lib/practice/categories';
import { adminPractice, adminPracticeEdit } from '@/routes';
import type { AdminPracticeSetData, AdminPracticeSetView } from '@/types/admin';

export function PublishedPracticeSet({ set, questions }: AdminPracticeSetData) {
    const router = useRouter();
    const [busy, setBusy] = useState(false);

    const run = async (request: Promise<{ ok: boolean; data: { message?: string } }>, done: (data: never) => void) => {
        setBusy(true);
        const result = await request.catch(() => null);
        setBusy(false);
        if (!result?.ok) {
            toast.error(result?.data.message ?? 'The server could not be reached. Please try again.');

            return;
        }
        done(result.data as never);
    };

    const toggle = () =>
        run(apiRequest('put', api.admin.practiceSet(set.id), { skill: set.skill, title: set.title, passage: set.passage, transcript: set.transcript, level_rules: set.level_rules, active: !set.active }), () => {
            toast.success(set.active ? 'The set is hidden from learners.' : 'The set is visible again.');
            router.refresh();
        });

    const duplicate = () =>
        run(apiRequest<{ set: AdminPracticeSetView }>('post', api.admin.practiceDuplicate(set.id)), (data: { set: AdminPracticeSetView }) => {
            toast.success('Draft copy made. Edit it, then publish it.');
            router.push(adminPracticeEdit(data.set.id));
        });

    return (
        <div className="grid gap-6">
            <Notice>This set is published, so its content is fixed. Duplicate it to make changes, then hide this one.</Notice>
            <Panel id="published-set" title={set.title} description={`${adminCategories[set.skill].label}, ${plural(questions.length, 'question')}, ${set.active ? 'visible to learners' : 'hidden from learners'}.`}>
                <div className="grid gap-5">
                    {set.audio_url && <AudioPlayer src={set.audio_url} label="Audio" />}
                    {set.passage && <p className="max-w-[68ch] whitespace-pre-line">{set.passage}</p>}
                    <ol className="grid list-decimal gap-2 pl-5 text-[0.9375rem]">
                        {questions.map((question, index) => (
                            <li key={index}>{question.prompt}</li>
                        ))}
                    </ol>
                </div>
            </Panel>
            <div className="flex flex-wrap items-center gap-4">
                <PixelButton disabled={busy} onClick={() => void duplicate()}>
                    Duplicate as draft
                </PixelButton>
                <PixelButton variant="ghost" disabled={busy} onClick={() => void toggle()}>
                    {set.active ? 'Hide from learners' : 'Show to learners'}
                </PixelButton>
                <PixelButton variant="ghost" disabled={busy} onClick={() => router.push(adminPractice())}>
                    Back to practice sets
                </PixelButton>
            </div>
        </div>
    );
}

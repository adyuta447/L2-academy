/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { useRouter } from 'next/navigation';
import { useEffect, useRef, useState } from 'react';
import { Notice } from '@/components/atoms/notice';
import { PixelButton } from '@/components/atoms/pixel-button';
import { ProgressBar } from '@/components/atoms/progress-bar';
import { Panel } from '@/components/molecules/panel';
import { useMediaRecovery } from '@/hooks/use-media-recovery';
import { apiSrc } from '@/lib/api/base';
import { api } from '@/lib/api/endpoints';
import { apiRequest } from '@/lib/api/request';
import { clock } from '@/lib/clock';
import { watchRange } from '@/lib/learn/watch-range';
import type { WatchRange } from '@/lib/learn/watch-range';
import type { LessonVideoState } from '@/types/learn';

interface LessonVideoProps {
    lessonId: number;
    title: string;
    video: LessonVideoState;
}

const firstReport = 1;
const reportEvery = 10;
const longestStep = 3;

export function LessonVideo({ lessonId, title, video }: LessonVideoProps) {
    const router = useRouter();
    const stretch = useRef<WatchRange | null>(null);
    const pending = useRef<WatchRange[]>([]);
    const sending = useRef(false);
    const reported = useRef(false);
    const [watched, setWatched] = useState(video.watched_seconds);
    const [completed, setCompleted] = useState(video.completed);
    const [unsaved, setUnsaved] = useState(false);
    const { failed, onError, onPlaying } = useMediaRecovery();

    const send = async () => {
        if (sending.current) {
            return;
        }
        sending.current = true;

        while (pending.current.length > 0) {
            const [from, to] = pending.current[0];
            const result = await apiRequest<LessonVideoState>('post', api.learn.progress(lessonId), { from, to }).catch(() => null);
            if (!result?.ok && result?.status !== 422) {
                setUnsaved(true);
                break;
            }

            pending.current.shift();
            if (result.ok) {
                setUnsaved(false);
                setWatched(result.data.watched_seconds);
                if (result.data.completed && !completed) {
                    setCompleted(true);
                    router.refresh();
                }
            }
        }

        sending.current = false;
    };

    const report = () => {
        const range = stretch.current && watchRange(stretch.current, video.duration_seconds);
        if (range) {
            pending.current.push(range);
        }
        stretch.current = null;
        reported.current = true;
        if (pending.current.length > 0 && !completed) {
            void send();
        }
    };

    const track = (element: HTMLVideoElement) => {
        const now = element.currentTime;
        const current = stretch.current;

        if (element.seeking || completed) {
            return;
        }
        if (!current || now < current[1] || now - current[1] > longestStep) {
            if (current) {
                report();
            }
            stretch.current = [now, now];

            return;
        }

        stretch.current = [current[0], now];
        if (now - current[0] >= (reported.current ? reportEvery : firstReport)) {
            report();
            stretch.current = [now, now];
        }
    };

    const latest = useRef(report);
    useEffect(() => {
        latest.current = report;
    });
    useEffect(() => {
        const save = () => document.hidden && latest.current();
        document.addEventListener('visibilitychange', save);

        return () => {
            document.removeEventListener('visibilitychange', save);
            latest.current();
        };
    }, []);

    return (
        <Panel id="video-title" title="Watch the lesson" description={completed ? 'You have watched this video. The quiz below is open.' : 'Watch the whole video to open the quiz. Parts you skip do not count.'}>
            <video
                src={apiSrc(video.url)}
                controls
                playsInline
                preload="metadata"
                aria-label={title}
                className="aspect-video w-full bg-l2-indigo"
                onTimeUpdate={(event) => track(event.currentTarget)}
                onSeeking={report}
                onPause={report}
                onEnded={report}
                onPlaying={onPlaying}
                onError={(event) => void onError(event)}
            />
            {!completed && (
                <div className="mt-4 grid gap-2">
                    <p className="l2-pixel text-l2-muted tabular-nums">
                        {clock(watched)} of {clock(video.duration_seconds)} watched
                    </p>
                    <ProgressBar value={Math.min(1, watched / Math.max(1, video.duration_seconds))} />
                </div>
            )}
            <div aria-live="polite">
                {failed && <Notice className="mt-4">The video could not be played. Check your connection, then reload this page.</Notice>}
                {unsaved && !completed && (
                    <div className="mt-4 flex flex-wrap items-center gap-4">
                        <p className="text-[0.9375rem]">Your watch progress was not saved. Check your connection.</p>
                        <PixelButton variant="ghost" size="sm" onClick={() => void send()}>
                            Try again
                        </PixelButton>
                    </div>
                )}
            </div>
        </Panel>
    );
}

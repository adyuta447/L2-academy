/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { useRef, useState } from 'react';
import { PixelButton } from '@/components/atoms/pixel-button';
import { Waveform } from '@/components/atoms/waveform';
import { useMediaRecovery } from '@/hooks/use-media-recovery';
import { apiSrc } from '@/lib/api/base';
import { clock } from '@/lib/clock';
import { cn } from '@/lib/utils';

const playIcon = [[2, 0, 8], [3, 1, 6], [4, 2, 4], [5, 3, 2]];
const pauseIcon = [[1, 0, 8], [2, 0, 8], [5, 0, 8], [6, 0, 8]];

interface AudioPlayerProps {
    src: string;
    label?: string;
    className?: string;
}

export function AudioPlayer({ src, label = 'Listen', className }: AudioPlayerProps) {
    const audio = useRef<HTMLAudioElement>(null);
    const { failed, onError, onPlaying } = useMediaRecovery();
    const [playing, setPlaying] = useState(false);
    const [time, setTime] = useState(0);
    const [duration, setDuration] = useState(0);
    const progress = duration > 0 ? time / duration : 0;

    const toggle = () => {
        if (playing) {
            audio.current?.pause();
        } else {
            void audio.current?.play().catch(() => undefined);
        }
    };

    const seek = (value: number) => {
        if (audio.current) {
            audio.current.currentTime = value;
        }
        setTime(value);
    };

    return (
        <div className={cn('notch-2 flex items-center gap-3 bg-l2-alice p-3 sm:gap-4', className)}>
            <PixelButton size="sm" onClick={toggle} aria-label={playing ? `Pause ${label.toLowerCase()} audio` : `Play ${label.toLowerCase()} audio`} className="size-11 shrink-0 px-0!">
                <svg viewBox="0 0 8 8" width="16" height="16" shapeRendering="crispEdges" fill="currentColor" aria-hidden="true">
                    {(playing ? pauseIcon : playIcon).map(([x, y, h]) => (
                        <rect key={`${x}-${y}`} x={x} y={y} width="1" height={h} />
                    ))}
                </svg>
            </PixelButton>
            <div className="min-w-0 flex-1">
                <div className="flex items-baseline justify-between gap-3">
                    <span className="l2-pixel text-l2-royal">{label}</span>
                    <span className="l2-pixel text-l2-muted tabular-nums">
                        {clock(time)} / {clock(duration)}
                    </span>
                </div>
                <div className="relative mt-2 has-[:focus-visible]:outline-3 has-[:focus-visible]:outline-offset-2 has-[:focus-visible]:outline-[var(--focus)]">
                    <Waveform progress={progress} bars={32} rest="#fff" barClassName="flex-1" />
                    <input
                        type="range"
                        min={0}
                        max={duration || 0}
                        step={0.1}
                        value={time}
                        onChange={(event) => seek(Number(event.target.value))}
                        aria-label={`Seek ${label.toLowerCase()} audio`}
                        aria-valuetext={`${clock(time)} of ${clock(duration)}`}
                        className="absolute inset-0 h-full w-full cursor-pointer opacity-0"
                    />
                </div>
                <p role="status" className="text-[0.875rem] not-empty:mt-2">
                    {failed ? 'The audio could not be played. Check your connection, then reload this page.' : ''}
                </p>
            </div>
            <audio
                ref={audio}
                src={apiSrc(src)}
                preload="metadata"
                onLoadedMetadata={(event) => setDuration(event.currentTarget.duration)}
                onTimeUpdate={(event) => setTime(event.currentTarget.currentTime)}
                onPlay={() => setPlaying(true)}
                onPlaying={onPlaying}
                onError={(event) => void onError(event)}
                onPause={() => setPlaying(false)}
                onEnded={() => setPlaying(false)}
            />
        </div>
    );
}

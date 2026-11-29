/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { answerLetter } from '@/lib/landing/answer-letter';

interface WritingStimulusProps {
    parts: string[];
    picked: number | null;
}

export function WritingStimulus({ parts, picked }: WritingStimulusProps) {
    return (
        <p className="mt-4 text-[1.0625rem] leading-[2.2]">
            {parts.map((part, i) => (
                <span key={part}>
                    <span className="underline decoration-2 underline-offset-[6px]" style={{ textDecorationColor: picked === i ? 'var(--purple)' : undefined }}>
                        {part}
                    </span>
                    <sup className="l2-pixel ml-0.5 text-l2-purple">{answerLetter(i)}</sup>{' '}
                </span>
            ))}
        </p>
    );
}

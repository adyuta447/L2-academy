/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
interface ReadingStimulusProps {
    passage: string;
    highlight: string;
}

export function ReadingStimulus({ passage, highlight }: ReadingStimulusProps) {
    const [before, after] = passage.split(highlight);

    return (
        <p className="notch mt-4 bg-l2-alice px-4 py-3 text-[0.9375rem] leading-relaxed">
            {before}
            <mark className="bg-l2-purple px-1 text-white">{highlight}</mark>
            {after}
        </p>
    );
}

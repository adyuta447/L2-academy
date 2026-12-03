/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Notice } from "@/components/atoms/notice";
import { AudioPlayer } from "@/components/molecules/audio-player";
import type { MockQuestion } from "@/types/mock-test";

interface QuestionMediaProps extends Pick<
    MockQuestion,
    "audio" | "transcript"
> {
    showTranscript?: boolean;
}

export function QuestionMedia({
    audio,
    transcript,
    showTranscript = false,
}: QuestionMediaProps) {
    return (
        <>
            {audio && <AudioPlayer src={audio} className="mb-4 max-w-[68ch]" />}
            {transcript && (showTranscript || !audio) && (
                <Notice className="mb-4 max-w-[68ch]">
                    <span className="l2-pixel mr-2 text-l2-royal">
                        Transcript
                    </span>
                    {transcript}
                </Notice>
            )}
        </>
    );
}

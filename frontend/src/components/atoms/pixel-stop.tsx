/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
interface PixelStopProps {
    text: string;
    color?: string;
}

export function PixelStop({
    text,
    color = "var(--l2-accent)",
}: PixelStopProps) {
    const sentences = text.split(/(?<=\.)\s+/);

    return (
        <>
            {sentences.map((sentence, i) => {
                const separator = i < sentences.length - 1 ? " " : "";

                if (!sentence.endsWith(".")) {
                    return sentence + separator;
                }

                const body = sentence.slice(0, -1);
                const lastSpace = body.lastIndexOf(" ");

                return (
                    <span key={i}>
                        {body.slice(0, lastSpace + 1)}
                        <span className="whitespace-nowrap">
                            {body.slice(lastSpace + 1)}
                            <span className="sr-only">.</span>
                            <span
                                className="l2-stop"
                                style={{ background: color }}
                                aria-hidden="true"
                            />
                        </span>
                        {separator}
                    </span>
                );
            })}
        </>
    );
}

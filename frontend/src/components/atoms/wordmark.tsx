/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
interface WordmarkProps {
    inverted?: boolean;
}

export function Wordmark({ inverted = false }: WordmarkProps) {
    return (
        <img
            src={inverted ? '/images/landing/logo/l2-horizontal-white.svg' : '/images/landing/logo/l2-horizontal-color.svg'}
            alt="L2 Academy, Language & Logic"
            width={665}
            height={200}
            className="h-11 w-auto sm:h-12"
        />
    );
}

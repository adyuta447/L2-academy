/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Pixel } from "@/components/atoms/pixel";
import type { Sprite } from "@/components/atoms/pixel-art";

interface SocialLinkProps {
    owner: string;
    network: string;
    sprite: Sprite;
    url?: string;
}

export function SocialLink({ owner, network, sprite, url }: SocialLinkProps) {
    if (!url) {
        return (
            <span
                className="l2-social notch"
                data-empty
                title={`${network} link coming soon`}
            >
                <Pixel sprite={sprite} scale={0.55} />
                <span className="sr-only">{network} link coming soon</span>
            </span>
        );
    }

    return (
        <a
            href={url}
            target="_blank"
            rel="noopener noreferrer"
            className="l2-social notch"
            aria-label={`${owner} on ${network}`}
        >
            <Pixel sprite={sprite} scale={0.55} />
        </a>
    );
}

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
interface ParsedSprite {
    width: number;
    height: number;
    body: string;
}

const cache = new Map<string, ParsedSprite>();

export function parseSprite(sprite: string): ParsedSprite {
    let parsed = cache.get(sprite);

    if (!parsed) {
        const [, width, height] = /viewBox="0 0 (\d+) (\d+)"/.exec(sprite) ?? [];
        const body = sprite.slice(sprite.indexOf('>') + 1, sprite.lastIndexOf('</svg>')).replace(/<!--[\s\S]*?-->/g, '');
        parsed = { width: Number(width), height: Number(height), body };
        cache.set(sprite, parsed);
    }

    return parsed;
}

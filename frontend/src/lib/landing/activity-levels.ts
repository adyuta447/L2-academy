/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */

export function activityLevels(days: number): number[] {
    return Array.from({ length: days }, (_, day) => {
        let hash = Math.imul(day + 1, 0x27d4eb2d);
        hash ^= hash >>> 15;
        hash = Math.imul(hash, 0x165667b1);
        hash ^= hash >>> 13;

        return Math.min(3, ((hash >>> 0) % 4) + Math.floor(day / 70));
    });
}

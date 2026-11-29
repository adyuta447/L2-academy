/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { CSSProperties } from 'react';

export function accentStyle(color: string): CSSProperties {
    return { ['--l2-accent' as string]: color };
}

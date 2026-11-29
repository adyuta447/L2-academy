/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { CSSProperties } from 'react';

export function delayStyle(seconds: number): CSSProperties {
    return { ['--d' as string]: `${seconds}s` };
}

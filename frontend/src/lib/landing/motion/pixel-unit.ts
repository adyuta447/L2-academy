/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
export function pixelUnit(root: HTMLElement): number {
    return parseFloat(getComputedStyle(root).getPropertyValue('--px')) || 4;
}

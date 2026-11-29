/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
export function selectAll<T extends HTMLElement = HTMLElement>(root: ParentNode, selector: string): T[] {
    return [...root.querySelectorAll<T>(selector)];
}

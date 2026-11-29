/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
export function selectOne<T extends HTMLElement = HTMLElement>(root: ParentNode, selector: string): T | null {
    return root.querySelector<T>(selector);
}

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
interface MockOptionsProps {
    options?: string[];
    parts?: string[];
}

export function mockOptions({ options, parts }: MockOptionsProps): string[] {
    return parts ?? options ?? [];
}

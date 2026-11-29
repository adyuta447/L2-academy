/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { LandingPage } from '@/types/landing';
import { home } from '@/routes';

export function sectionHref(id: string, current: LandingPage): string {
    return current === 'home' ? `#${id}` : `${home()}#${id}`;
}

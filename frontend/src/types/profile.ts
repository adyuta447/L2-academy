import type { Access, CefrLevel } from '@/types/dashboard';

export interface ProfileData {
    level: CefrLevel | null;
    access: Access | null;
}

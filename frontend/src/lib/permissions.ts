import type { User } from '@/types';

export type Permission = 'manage-content';

const grants: Record<Permission, User['role'][]> = {
    'manage-content': ['admin'],
};

export function can(user: Pick<User, 'role'> | null | undefined, permission: Permission): boolean {
    return !!user && grants[permission].includes(user.role);
}

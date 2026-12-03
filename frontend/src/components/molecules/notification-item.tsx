/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { timeAgo } from '@/lib/dashboard/format';
import { cn } from '@/lib/utils';
import type { AppNotification } from '@/types/notification';

interface NotificationItemProps {
    notification: AppNotification;
    now: number;
}

export function NotificationItem({ notification, now }: NotificationItemProps) {
    return (
        <span className="grid grid-cols-[0.5rem_minmax(0,1fr)] items-baseline gap-x-3">
            <span aria-hidden="true" className={cn('size-2 self-center', notification.read ? 'bg-transparent' : 'bg-l2-royal')} />
            <span className={cn('text-[0.9375rem] font-semibold', notification.read ? 'text-l2-muted' : 'text-l2-indigo')}>
                {!notification.read && <span className="sr-only">Unread: </span>}
                {notification.title}
            </span>
            <span className="col-start-2 mt-0.5 text-[0.8125rem] leading-snug text-l2-muted">{notification.body}</span>
            <span className="l2-pixel col-start-2 mt-1.5 text-l2-muted">{timeAgo(notification.created_at, now)}</span>
        </span>
    );
}

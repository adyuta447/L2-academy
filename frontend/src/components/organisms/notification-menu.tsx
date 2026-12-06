/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import Link from 'next/link';
import { useEffect, useState } from 'react';
import { Pixel } from '@/components/atoms/pixel';
import { bell } from '@/components/atoms/pixel-art';
import { NotificationItem } from '@/components/molecules/notification-item';
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu';
import { api } from '@/lib/api/endpoints';
import { apiRequest } from '@/lib/api/request';
import { cn } from '@/lib/utils';
import type { AppNotification } from '@/types/notification';

const itemClass = 'notch block cursor-pointer rounded-none px-2 py-2.5 focus:bg-l2-alice';

export function NotificationMenu({ className }: { className?: string }) {
    const [notifications, setNotifications] = useState<AppNotification[]>([]);
    const [now, setNow] = useState(0);
    const unread = notifications.filter((notification) => !notification.read).length;

    useEffect(() => {
        let active = true;
        apiRequest<{ notifications?: AppNotification[] }>('get', api.notifications.index)
            .then((result) => {
                if (active && result.ok && Array.isArray(result.data.notifications)) {
                    setNotifications(result.data.notifications);
                    setNow(Date.now());
                }
            })
            .catch(() => undefined);

        return () => {
            active = false;
        };
    }, []);

    const markAllRead = () => {
        setNotifications((current) => current.map((notification) => ({ ...notification, read: true })));
        void apiRequest('post', api.notifications.readAll).catch(() => undefined);
    };

    return (
        <DropdownMenu>
            <DropdownMenuTrigger asChild>
                <button
                    type="button"
                    aria-label={unread > 0 ? `Notifications, ${unread} unread` : 'Notifications'}
                    className={cn('l2-btn l2-btn--ghost l2-btn--sm notch relative size-10 shrink-0 px-0!', className)}
                >
                    <Pixel sprite={bell} style={{ width: 20, height: 18 }} />
                    {unread > 0 && (
                        <span aria-hidden="true" className="l2-pixel absolute -top-2 -right-2 grid h-5 min-w-5 place-items-center bg-[var(--red)] px-1 text-[0.625rem] text-white">
                            {unread}
                        </span>
                    )}
                </button>
            </DropdownMenuTrigger>
            <DropdownMenuContent
                align="end"
                sideOffset={10}
                className="l2 notch-2 grid w-[min(22rem,calc(100vw-2rem))] gap-1 border-0 bg-white p-2 shadow-[inset_0_0_0_2px_var(--ink),0_var(--px)_0_0_var(--ink)]"
            >
                <div className="flex items-center justify-between gap-3 px-2 pt-1 pb-2">
                    <p className="l2-title font-extrabold">Notifications</p>
                    {unread > 0 && (
                        <DropdownMenuItem
                            onSelect={(event) => {
                                event.preventDefault();
                                markAllRead();
                            }}
                            className="l2-link cursor-pointer rounded-none p-0 text-[0.8125rem] font-semibold focus:bg-transparent focus:text-l2-royal"
                        >
                            Mark all as read
                        </DropdownMenuItem>
                    )}
                </div>
                {notifications.length > 0 ? (
                    <div className="grid max-h-[min(24rem,60vh)] gap-1 overflow-y-auto border-t-2 border-[var(--line)] pt-2">
                        {notifications.map((notification) =>
                            notification.href ? (
                                <DropdownMenuItem key={notification.id} asChild className={itemClass}>
                                    <Link prefetch={false} href={notification.href}>
                                        <NotificationItem notification={notification} now={now} />
                                    </Link>
                                </DropdownMenuItem>
                            ) : (
                                <DropdownMenuItem key={notification.id} className={itemClass}>
                                    <NotificationItem notification={notification} now={now} />
                                </DropdownMenuItem>
                            ),
                        )}
                    </div>
                ) : (
                    <p className="border-t-2 border-[var(--line)] px-2 py-6 text-center text-[0.9375rem] text-l2-muted">You are all caught up.</p>
                )}
            </DropdownMenuContent>
        </DropdownMenu>
    );
}

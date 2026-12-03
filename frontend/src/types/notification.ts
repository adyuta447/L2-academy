export interface AppNotification {
    id: number;
    title: string;
    body: string;
    href: string | null;
    created_at: string;
    read: boolean;
}

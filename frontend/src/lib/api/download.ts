import { apiUrl } from '@/lib/api/base';
import { unwrap } from '@/lib/api/jsend';
import { refreshSession } from '@/lib/api/request';

export async function download(url: string, filename: string): Promise<string | null> {
    const get = () => fetch(apiUrl + url, { credentials: 'include' });
    let response = await get().catch(() => null);
    if (response?.status === 401 && (await refreshSession())) {
        response = await get().catch(() => null);
    }
    if (!response) {
        return 'The server could not be reached. Please try again.';
    }
    if (!response.ok) {
        const body = unwrap(await response.json().catch(() => null)) as { message?: string } | null;

        return body?.message ?? 'The file could not be downloaded.';
    }

    const link = document.createElement('a');
    link.href = URL.createObjectURL(await response.blob());
    link.download = filename;
    link.click();
    URL.revokeObjectURL(link.href);

    return null;
}

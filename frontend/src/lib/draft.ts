export function readDraft<T>(key: string): T | null {
    try {
        return JSON.parse(sessionStorage.getItem(key) ?? 'null') as T | null;
    } catch {
        return null;
    }
}

export function writeDraft(key: string, value: unknown) {
    try {
        sessionStorage.setItem(key, JSON.stringify(value));
    } catch {
        return;
    }
}

export function clearDraft(key: string) {
    try {
        sessionStorage.removeItem(key);
    } catch {
        return;
    }
}

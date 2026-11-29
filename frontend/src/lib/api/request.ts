export interface ApiResult<T = Record<string, unknown>> {
    ok: boolean;
    status: number;
    data: T & { message?: string; redirect?: string };
    errors: Record<string, string>;
}

export type ApiMethod = 'get' | 'post' | 'put' | 'patch' | 'delete';

export async function apiRequest<T = Record<string, unknown>>(method: ApiMethod, url: string, body?: unknown): Promise<ApiResult<T>> {
    const isForm = body instanceof FormData;
    const response = await fetch(url, {
        method: method.toUpperCase(),
        credentials: 'same-origin',
        headers: {
            Accept: 'application/json',
            ...(body !== undefined && !isForm ? { 'Content-Type': 'application/json' } : {}),
        },
        body: body === undefined ? undefined : isForm ? body : JSON.stringify(body),
    });

    const data = (await response.json().catch(() => ({}))) as ApiResult<T>['data'] & { errors?: Record<string, string | string[]> };
    const errors: Record<string, string> = {};
    for (const [field, value] of Object.entries(data.errors ?? {})) {
        errors[field] = Array.isArray(value) ? value[0] : value;
    }

    if (response.status === 422 && Object.keys(errors).length === 0 && data.message) {
        errors.message = data.message;
    }

    return { ok: response.ok, status: response.status, data, errors };
}

import { apiUrl } from "@/lib/api/base";
import { fieldErrors, unwrap } from "@/lib/api/jsend";

export interface ApiResult<T = Record<string, unknown>> {
    ok: boolean;
    status: number;
    data: T & { message?: string; redirect?: string };
    errors: Record<string, string>;
}

export type ApiMethod = "get" | "post" | "put" | "patch" | "delete";

const signInPaths = /^\/api\/auth\/(login|register|logout|refresh)$/;

let refreshing: Promise<boolean> | null = null;

export function refreshSession(): Promise<boolean> {
    refreshing ??= fetch(`${apiUrl}/api/auth/refresh`, {
        method: "POST",
        credentials: "include",
        headers: { Accept: "application/json" },
    })
        .then((response) => response.ok)
        .catch(() => false)
        .finally(() => {
            refreshing = null;
        });

    return refreshing;
}

function send(
    method: ApiMethod,
    url: string,
    body?: unknown,
): Promise<Response> {
    const isForm = body instanceof FormData;

    return fetch(apiUrl + url, {
        method: method.toUpperCase(),
        credentials: "include",
        headers: {
            Accept: "application/json",
            ...(body !== undefined && !isForm
                ? { "Content-Type": "application/json" }
                : {}),
        },
        body:
            body === undefined
                ? undefined
                : isForm
                  ? body
                  : JSON.stringify(body),
    });
}

export async function apiRequest<T = Record<string, unknown>>(
    method: ApiMethod,
    url: string,
    body?: unknown,
): Promise<ApiResult<T>> {
    let response = await send(method, url, body);
    if (
        response.status === 401 &&
        !signInPaths.test(url) &&
        (await refreshSession())
    ) {
        response = await send(method, url, body);
    }

    const data = unwrap(
        await response.json().catch(() => null),
    ) as ApiResult<T>["data"];
    const errors = fieldErrors(response.status, data);

    return { ok: response.ok, status: response.status, data, errors };
}

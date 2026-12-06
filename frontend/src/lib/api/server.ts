import "server-only";
import { cookies } from "next/headers";
import { notFound, redirect } from "next/navigation";
import { unwrap } from "@/lib/api/jsend";
import { demoGet, demoRole, isDemo } from "@/lib/demo";

const apiUrl = process.env.API_URL ?? "http://localhost:8080";

export async function apiGet<T>(path: string): Promise<T> {
    if (isDemo) {
        const role = await demoRole();
        if (!role) {
            redirect("/login");
        }
        const data = demoGet(path, role);
        if (data === undefined) {
            notFound();
        }
        if (
            typeof data === "object" &&
            data !== null &&
            "redirect" in data &&
            typeof data.redirect === "string"
        ) {
            redirect(data.redirect);
        }

        return data as T;
    }

    const cookieHeader = (await cookies()).toString();
    let response: Response;

    try {
        response = await fetch(apiUrl + path, {
            headers: { Accept: "application/json", Cookie: cookieHeader },
            cache: "no-store",
        });
    } catch {
        throw new Error(`The API at ${apiUrl} is unreachable.`);
    }

    const body = unwrap(await response.json().catch(() => null)) as T & {
        redirect?: string;
    };

    if (body.redirect) {
        redirect(body.redirect);
    }

    if (response.status === 401) {
        redirect("/login");
    }

    if (response.status === 404) {
        notFound();
    }

    if (!response.ok) {
        throw new Error(`GET ${path} failed with ${response.status}.`);
    }

    return body;
}

type Body = Record<string, unknown>;

const isObject = (value: unknown): value is Body =>
    typeof value === "object" && value !== null && !Array.isArray(value);

export function unwrap(body: unknown): Body {
    if (!isObject(body)) {
        return {};
    }
    if (body.status === "success" || body.status === "fail") {
        return isObject(body.data) ? body.data : {};
    }

    return body;
}

export function fieldErrors(
    status: number,
    data: Body,
): Record<string, string> {
    if (isObject(data.errors)) {
        return Object.fromEntries(
            Object.entries(data.errors).map(([field, value]) => [
                field,
                String(Array.isArray(value) ? value[0] : value),
            ]),
        );
    }
    if (status !== 422) {
        return {};
    }

    return Object.fromEntries(
        Object.entries(data).filter(
            (entry): entry is [string, string] =>
                entry[0] !== "redirect" && typeof entry[1] === "string",
        ),
    );
}

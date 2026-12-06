export type WatchRange = [from: number, to: number];

export function watchRange([from, to]: WatchRange, duration: number): WatchRange | null {
    const start = Math.floor(from);
    const end = Math.min(Math.ceil(to), duration);

    return to > from && end > start ? [start, end] : null;
}

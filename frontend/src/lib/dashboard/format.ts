const dateFormat = new Intl.DateTimeFormat("en-GB", {
    day: "numeric",
    month: "long",
    year: "numeric",
    timeZone: "Asia/Jakarta",
});

export function formatDate(iso: string): string {
    return dateFormat.format(new Date(iso));
}

export function plural(count: number, word: string): string {
    return `${count} ${word}${count === 1 ? "" : "s"}`;
}

export function timeLeft(
    endsAt: string,
    now: Date = new Date(),
): { months: number; days: number } {
    const end = new Date(endsAt);
    const addMonths = (count: number) => {
        const date = new Date(now);
        date.setMonth(date.getMonth() + count);

        return date;
    };

    let months = 0;
    while (addMonths(months + 1) <= end) {
        months++;
    }

    return {
        months,
        days: Math.max(
            0,
            Math.ceil(
                (end.getTime() - addMonths(months).getTime()) / 86_400_000,
            ),
        ),
    };
}

export function formatTimeLeft(endsAt: string, now?: Date): string {
    const { months, days } = timeLeft(endsAt, now);

    if (months === 0 && days === 0) {
        return "Ends today";
    }
    if (months === 0) {
        return `${plural(days, "day")} left`;
    }

    return days === 0
        ? `${plural(months, "month")} left`
        : `${plural(months, "month")} ${plural(days, "day")} left`;
}

const relative = new Intl.RelativeTimeFormat("en", { numeric: "auto" });

export function timeAgo(iso: string, now: number): string {
    const minutes = Math.round((new Date(iso).getTime() - now) / 60_000);
    if (minutes > -60) {
        return relative.format(Math.min(minutes, 0), "minute");
    }
    const hours = Math.round(minutes / 60);

    return hours > -24
        ? relative.format(hours, "hour")
        : relative.format(Math.round(hours / 24), "day");
}

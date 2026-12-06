export function clock(seconds: number) {
    const whole = Number.isFinite(seconds) ? Math.floor(seconds) : 0;

    return `${Math.floor(whole / 60)}:${String(whole % 60).padStart(2, '0')}`;
}

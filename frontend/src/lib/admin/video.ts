const maxBytes = 200 * 1024 * 1024;
const maxSeconds = 4 * 3600;

export const videoTypes = "video/mp4,video/webm";

export async function checkVideo(
    file: File,
): Promise<{ problem: string } | { seconds: number }> {
    if (!videoTypes.split(",").includes(file.type)) {
        return { problem: "Choose an MP4 or WebM file." };
    }
    if (file.size > maxBytes) {
        return {
            problem: "The video is larger than 200 MB. Compress it first.",
        };
    }

    const seconds = await readSeconds(file);
    if (!Number.isFinite(seconds) || seconds <= 0) {
        return {
            problem:
                "The length of this video could not be read. Export it again as MP4.",
        };
    }
    if (seconds > maxSeconds) {
        return { problem: "The video is longer than 4 hours." };
    }

    return { seconds: Math.max(1, Math.round(seconds)) };
}

function readSeconds(file: File): Promise<number> {
    return new Promise((resolve) => {
        const video = document.createElement("video");
        const url = URL.createObjectURL(file);
        const finish = (seconds: number) => {
            URL.revokeObjectURL(url);
            resolve(seconds);
        };
        video.preload = "metadata";
        video.onloadedmetadata = () => finish(video.duration);
        video.onerror = () => finish(Number.NaN);
        video.src = url;
    });
}

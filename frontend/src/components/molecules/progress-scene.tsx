/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Pixel } from "@/components/atoms/pixel";
import { chart } from "@/components/atoms/pixel-art";

export function ProgressScene() {
    const bars = [
        { label: "Materials", value: 62 },
        { label: "Exercises", value: 48 },
        { label: "Mock tests", value: 25 },
    ];

    return (
        <div className="absolute inset-0 grid place-items-center px-[8%]">
            <div className="notch-2 px-outline w-full max-w-[24rem] bg-white p-5">
                <div className="flex items-start justify-between">
                    <p className="l2-title text-lg">This week</p>
                    <span className="[--ps:1]">
                        <Pixel
                            sprite={chart}
                            style={{ width: 40, height: 32 }}
                        />
                    </span>
                </div>
                <ul className="mt-4 space-y-4">
                    {bars.map((bar) => (
                        <li key={bar.label}>
                            <span className="flex justify-between text-[0.9375rem]">
                                {bar.label}
                                <span className="l2-pixel">
                                    <span data-s3-count={bar.value}>
                                        {bar.value}
                                    </span>
                                    %
                                </span>
                            </span>
                            <span className="mt-2 block h-[calc(var(--px)*2)] bg-l2-alice">
                                <span
                                    data-s3-bar
                                    className="block h-full bg-l2-royal"
                                    style={{ width: `${bar.value}%` }}
                                />
                            </span>
                        </li>
                    ))}
                </ul>
            </div>
        </div>
    );
}

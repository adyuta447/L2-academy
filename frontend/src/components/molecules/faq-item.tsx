"use client";

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
interface FaqItemProps {
    index: number;
    question: string;
    answer: string;
    open: boolean;
    onToggle: () => void;
}

export function FaqItem({
    index,
    question,
    answer,
    open,
    onToggle,
}: FaqItemProps) {
    return (
        <li data-open={open} className="l2-faq border-b-2 border-l2-indigo">
            <h3>
                <button
                    type="button"
                    id={`faq-q-${index}`}
                    aria-expanded={open}
                    aria-controls={`faq-a-${index}`}
                    onClick={onToggle}
                    className="l2-title group flex w-full items-center justify-between gap-6 py-6 text-left text-[1.1875rem] font-bold sm:text-[1.375rem]"
                >
                    <span className="transition-[translate] duration-200 group-hover:translate-x-[var(--px)]">
                        {question}
                    </span>
                    <span
                        className="notch grid size-10 shrink-0 place-items-center bg-l2-alice text-l2-royal group-hover:bg-l2-royal group-hover:text-white"
                        aria-hidden="true"
                    >
                        <svg
                            viewBox="0 0 7 7"
                            className="l2-faq__icon size-[14px]"
                            shapeRendering="crispEdges"
                        >
                            <rect
                                x="3"
                                y="0"
                                width="1"
                                height="7"
                                fill="currentColor"
                            />
                            <rect
                                x="0"
                                y="3"
                                width="7"
                                height="1"
                                fill="currentColor"
                            />
                        </svg>
                    </span>
                </button>
            </h3>
            <div
                id={`faq-a-${index}`}
                role="region"
                aria-labelledby={`faq-q-${index}`}
                className="l2-faq__panel"
                inert={!open}
            >
                <div>
                    <p className="max-w-[44rem] pb-7 text-l2-muted">{answer}</p>
                </div>
            </div>
        </li>
    );
}

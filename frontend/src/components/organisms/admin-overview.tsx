/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Cta } from "@/components/atoms/cta";
import { book, learner, medal, pencil } from "@/components/atoms/pixel-art";
import { ProgressBar } from "@/components/atoms/progress-bar";
import { PanelHeading } from "@/components/molecules/panel-heading";
import { StatCard } from "@/components/molecules/stat-card";
import { plural } from "@/lib/dashboard/format";
import { levels } from "@/lib/landing/content";
import { cn } from "@/lib/utils";
import {
    adminMaterials,
    adminMaterialsCreate,
    adminPractice,
    adminPracticeCreate,
    adminTryoutsCreate,
    adminTryoutsIndex,
} from "@/routes";
import type { AdminSummary, CefrLevel } from "@/types/dashboard";

interface AdminOverviewProps {
    summary: AdminSummary;
    levelCounts?: Record<CefrLevel, number>;
}

const tasks = [
    {
        title: "Lessons and quizzes",
        text: "A video, written notes and three quiz questions. Lessons open in order inside each level.",
        list: adminMaterials(),
        add: adminMaterialsCreate(),
        label: "lesson",
    },
    {
        title: "Practice sets",
        text: "Practice for each part of the TOEFL ITP, and the placement test.",
        list: adminPractice(),
        add: adminPracticeCreate(),
        label: "practice set",
    },
    {
        title: "Mock tests",
        text: "Full TOEFL ITP mocks with a time limit for every section.",
        list: adminTryoutsIndex(),
        add: adminTryoutsCreate(),
        label: "mock test",
    },
];

export function AdminOverview({ summary, levelCounts }: AdminOverviewProps) {
    const { drafts = 0, plans_ending_soon: endingSoon = 0 } = summary;
    const busiest = levelCounts
        ? Math.max(1, ...levels.map((level) => levelCounts[level]))
        : 1;
    const tracksAttention = summary.drafts !== undefined;
    const attention = [
        {
            count: drafts,
            text: `${plural(drafts, "draft")} not published yet. Drafts show a Draft tag in the lists below.`,
        },
        {
            count: endingSoon,
            text: `${plural(endingSoon, "learner plan")} ending in the next 7 days.`,
        },
    ].filter((item) => item.count > 0);

    return (
        <>
            <section
                aria-label="Content summary"
                className="grid grid-cols-2 gap-3 sm:gap-4 xl:grid-cols-4"
            >
                <StatCard
                    label="Lessons"
                    value={summary.materials}
                    note="With their quizzes"
                    sprite={book}
                />
                <StatCard
                    label="Practice sets"
                    value={summary.practice_sets}
                    note="Across all skills"
                    sprite={pencil}
                />
                <StatCard
                    label="Mock tests"
                    value={summary.mock_tests}
                    note="TOEFL ITP"
                    sprite={medal}
                />
                <StatCard
                    label="Active learners"
                    value={summary.active_learners}
                    note="In the last 30 days"
                    sprite={learner}
                />
            </section>

            <div
                className={cn(
                    "grid gap-4",
                    tracksAttention &&
                        "lg:grid-cols-[minmax(0,1.6fr)_minmax(0,1fr)]",
                )}
            >
                {levelCounts && (
                    <section
                        aria-labelledby="admin-levels-title"
                        className="notch-2 px-outline bg-white p-5 sm:p-6"
                    >
                        <h2
                            id="admin-levels-title"
                            className="l2-pixel text-l2-muted"
                        >
                            Learners by level
                        </h2>
                        <p className="mt-1 text-[0.9375rem] text-l2-muted">
                            The level each learner was placed at. Add content
                            where the bars are longest.
                        </p>
                        <ul className="mt-5 grid gap-3">
                            {levels.map((level) => (
                                <li
                                    key={level}
                                    className="grid grid-cols-[2.5rem_minmax(0,1fr)_3rem] items-center gap-3"
                                >
                                    <span className="l2-display">{level}</span>
                                    <ProgressBar
                                        value={levelCounts[level] / busiest}
                                    />
                                    <span className="text-right font-semibold tabular-nums">
                                        {levelCounts[level]}
                                    </span>
                                </li>
                            ))}
                        </ul>
                    </section>
                )}

                {tracksAttention && (
                    <section
                        aria-labelledby="admin-attention-title"
                        className="notch-2 px-outline flex flex-col bg-white p-5 sm:p-6"
                    >
                        <h2
                            id="admin-attention-title"
                            className="l2-pixel text-l2-muted"
                        >
                            Needs attention
                        </h2>
                        {attention.length > 0 ? (
                            <ul className="mt-4 grid gap-3">
                                {attention.map((item) => (
                                    <li
                                        key={item.text}
                                        className="notch bg-l2-alice p-4 text-[0.9375rem]"
                                    >
                                        {item.text}
                                    </li>
                                ))}
                            </ul>
                        ) : (
                            <p className="mt-4 text-[0.9375rem] text-l2-muted">
                                Nothing waiting right now.
                            </p>
                        )}
                    </section>
                )}
            </div>

            <section
                aria-labelledby="admin-tasks-title"
                className="flex flex-col gap-5"
            >
                <PanelHeading
                    id="admin-tasks-title"
                    title="Manage content"
                    text="Open a list to edit or publish, or add something new. Learners see it as soon as it is published."
                />
                <div className="grid gap-4 md:grid-cols-3">
                    {tasks.map((task) => (
                        <article
                            key={task.title}
                            className="notch-2 px-outline flex flex-col bg-white p-5 sm:p-6"
                        >
                            <h3 className="l2-title text-lg font-extrabold">
                                {task.title}
                            </h3>
                            <p className="mt-1 flex-1 text-[0.9375rem] text-l2-muted">
                                {task.text}
                            </p>
                            <div className="mt-5 flex flex-wrap gap-3">
                                <Cta href={task.list} size="sm" withArrow>
                                    Open list
                                </Cta>
                                <Cta href={task.add} size="sm" variant="ghost">
                                    Add {task.label}
                                </Cta>
                            </div>
                        </article>
                    ))}
                </div>
            </section>
        </>
    );
}

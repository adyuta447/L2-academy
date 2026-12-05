import {
    learn,
    learnMaterial,
    mockTestShow,
    practiceShow,
    preTest,
} from "@/routes";
import type {
    CefrLevel,
    DashboardAction,
    LastActivity,
} from "@/types/dashboard";

export interface NextStep {
    eyebrow: string;
    lead: string;
    action: DashboardAction;
}

const activityLabel: Record<LastActivity["kind"], string> = {
    material: "lesson",
    practice: "practice set",
    mock_test: "mock test",
};

export function activityHref(activity: LastActivity): string {
    if (activity.kind === "practice") {
        return practiceShow(activity.id);
    }
    if (activity.kind === "mock_test") {
        return mockTestShow(activity.id);
    }

    return learnMaterial(activity.id);
}

export function nextStep(
    level: CefrLevel | null,
    lastActivity: LastActivity | null,
): NextStep {
    if (!level) {
        return {
            eyebrow: "Start here",
            lead: "Take the pre-test first. It places you between A1 and C1, so your lessons start at the right level.",
            action: { label: "Take the pre-test", href: preTest() },
        };
    }

    if (lastActivity) {
        const skill =
            lastActivity.skill[0].toUpperCase() + lastActivity.skill.slice(1);

        return {
            eyebrow: "Pick up where you left off",
            lead: `You stopped at "${lastActivity.title}", a ${lastActivity.level} ${skill} ${activityLabel[lastActivity.kind]}.`,
            action: { label: "Continue", href: activityHref(lastActivity) },
        };
    }

    return {
        eyebrow: `Level ${level}`,
        lead: "Your path is ready. Lessons unlock in order, each one closing with a three question quiz.",
        action: { label: "Start learning", href: learn() },
    };
}

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { ReactNode } from "react";
import { BackLink } from "@/components/atoms/back-link";
import { PageIntro } from "@/components/molecules/page-intro";
import { AppPage } from "@/components/templates/app-page";

interface AdminEditorProps {
    back: { href: string; label: string };
    title: string;
    lead: string;
    children: ReactNode;
}

export function AdminEditor({ back, title, lead, children }: AdminEditorProps) {
    return (
        <AppPage
            className="l2-auth"
            innerClassName="grid max-w-[880px] grid-cols-[minmax(0,1fr)] gap-6"
        >
            <BackLink href={back.href}>{back.label}</BackLink>
            <PageIntro eyebrow="Admin" title={title} lead={lead} />
            {children}
        </AppPage>
    );
}

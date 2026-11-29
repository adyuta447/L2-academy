/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Container } from '@/components/atoms/container';
import { SectionHeading } from '@/components/molecules/section-heading';
import { TeamCard } from '@/components/molecules/team-card';
import { team } from '@/lib/landing/content';

export function Team() {
    return (
        <section id="team" aria-labelledby="team-title" className="bg-white py-24 lg:py-32">
            <Container>
                <div className="grid gap-x-[var(--gutter)] gap-y-6 lg:grid-cols-12 lg:items-end">
                    <SectionHeading id="team-title" text={team.heading} className="lg:col-span-7" />
                    <p data-reveal="up" className="max-w-[30rem] text-l2-muted lg:col-span-4 lg:col-start-9">
                        {team.lead}
                    </p>
                </div>

                <ul className="mt-14 grid grid-cols-1 gap-[var(--gutter)] sm:grid-cols-2 lg:mt-20 lg:grid-cols-4">
                    {team.members.map((member, i) => (
                        <li key={`${member.name}-${i}`}>
                            <TeamCard member={member} bobPhase={1 + i * 0.4} />
                        </li>
                    ))}
                </ul>
            </Container>
        </section>
    );
}

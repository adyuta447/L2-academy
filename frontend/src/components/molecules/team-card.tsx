/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import Image from 'next/image';
import { Pixel } from '@/components/atoms/pixel';
import { instagram, learner, linkedin } from '@/components/atoms/pixel-art';
import { PixelTag } from '@/components/atoms/pixel-tag';
import { SocialLink } from '@/components/atoms/social-link';

const socials = [
    { key: 'instagram', label: 'Instagram', sprite: instagram },
    { key: 'linkedin', label: 'LinkedIn', sprite: linkedin },
] as const;

interface TeamCardProps {
    member: {
        name: string;
        role: string;
        bio: string;
        photo?: string;
        instagram?: string;
        linkedin?: string;
        placeholder?: boolean;
    };
    bobPhase: number;
}

export function TeamCard({ member, bobPhase }: TeamCardProps) {
    return (
        <article className="notch-2 px-outline flex h-full flex-col bg-white">
            <div className="px-grid relative grid aspect-square place-items-center overflow-hidden bg-l2-alice">
                {member.photo ? (
                    <Image src={member.photo} alt={`Portrait of ${member.name}`} fill sizes="(min-width: 1024px) 25vw, (min-width: 640px) 50vw, 100vw" className="object-cover" />
                ) : (
                    <span data-bob={bobPhase} className="mt-6 [--ps:2] lg:[--ps:1.6]" aria-hidden="true">
                        <Pixel sprite={learner} />
                    </span>
                )}
                {member.placeholder && <PixelTag className="absolute top-4 left-4 bg-white text-l2-indigo">Profile coming soon</PixelTag>}
            </div>
            <div className="flex flex-1 flex-col border-t-2 border-l2-indigo p-6">
                <h3 className="l2-title text-[1.375rem] font-extrabold">{member.name}</h3>
                <p className="l2-pixel mt-2 text-l2-royal">{member.role}</p>
                <p className="mt-4 text-[0.9375rem] text-l2-muted">{member.bio}</p>
                <ul className="mt-auto flex gap-3 pt-6" aria-label={`${member.name} on social media`}>
                    {socials.map((social) => (
                        <li key={social.key}>
                            <SocialLink owner={member.name} network={social.label} sprite={social.sprite} url={member[social.key]} />
                        </li>
                    ))}
                </ul>
            </div>
        </article>
    );
}

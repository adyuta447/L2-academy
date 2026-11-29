/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { PixelStop } from '@/components/atoms/pixel-stop';
import { cn } from '@/lib/utils';

interface SectionHeadingProps {
    text: string;
    className?: string;
    id?: string;
    as?: 'h1' | 'h2';
}

export function SectionHeading({ text, className, id, as: Tag = 'h2' }: SectionHeadingProps) {
    return (
        <Tag id={id} data-split="lines" className={cn('l2-display text-[length:var(--t-xl)]', className)}>
            <PixelStop text={text} />
        </Tag>
    );
}

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import Image from "next/image";
import { PixelTag } from "@/components/atoms/pixel-tag";
import { cn } from "@/lib/utils";

interface FeaturedPostCardProps {
    post: {
        title: string;
        excerpt: string;
        category: string;
        image: string;
        alt: string;
    };
    className?: string;
}

export function FeaturedPostCard({ post, className }: FeaturedPostCardProps) {
    return (
        <article
            className={cn(
                "notch-2 px-outline flex flex-col bg-white",
                className,
            )}
        >
            <div data-reveal="pixel" className="l2-photo aspect-[16/10]">
                <Image
                    src={post.image}
                    alt={post.alt}
                    fill
                    sizes="(min-width: 1024px) 50vw, 100vw"
                />
            </div>
            <div className="p-6 sm:p-8">
                <div className="flex flex-wrap gap-2">
                    <PixelTag className="bg-l2-royal text-white">
                        {post.category}
                    </PixelTag>
                    <PixelTag className="bg-l2-alice text-l2-indigo">
                        Sample preview
                    </PixelTag>
                </div>
                <h3 className="l2-title mt-5 text-[length:var(--t-l)] font-extrabold">
                    {post.title}
                </h3>
                <p className="mt-3 max-w-[36rem] text-l2-muted">
                    {post.excerpt}
                </p>
                <p className="l2-pixel mt-6 text-l2-royal">
                    Article coming soon
                </p>
            </div>
        </article>
    );
}

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Container } from '@/components/atoms/container';
import { PixelTag } from '@/components/atoms/pixel-tag';
import { FeaturedPostCard } from '@/components/molecules/featured-post-card';
import { PostCard } from '@/components/molecules/post-card';
import { SectionHeading } from '@/components/molecules/section-heading';
import { blog } from '@/lib/landing/content';

interface BlogProps {
    headingAs?: 'h1' | 'h2';
}

export function Blog({ headingAs = 'h2' }: BlogProps) {
    const [featured, ...rest] = blog.posts;

    return (
        <section id="blog" aria-labelledby="blog-title" className="bg-l2-alice py-24 lg:py-36">
            <Container>
                <div className="grid gap-x-[var(--gutter)] gap-y-6 lg:grid-cols-12 lg:items-end">
                    <SectionHeading id="blog-title" as={headingAs} text={blog.heading} className="lg:col-span-7" />
                    <div className="lg:col-span-5">
                        <p data-reveal="up" className="text-l2-muted">
                            {blog.lead}
                        </p>
                        <ul className="mt-5 flex flex-wrap gap-2" aria-label="Planned categories">
                            {blog.categories.map((category) => (
                                <li key={category}>
                                    <PixelTag className="border-2 border-l2-indigo bg-white text-l2-indigo">{category}</PixelTag>
                                </li>
                            ))}
                        </ul>
                    </div>
                </div>

                <div className="mt-14 grid gap-[var(--gutter)] lg:mt-20 lg:grid-cols-12">
                    <FeaturedPostCard post={featured} className="lg:col-span-7" />

                    <ul className="flex flex-col gap-[var(--gutter)] lg:col-span-5">
                        {rest.map((post) => (
                            <li key={post.title}>
                                <PostCard post={post} />
                            </li>
                        ))}
                    </ul>
                </div>
            </Container>
        </section>
    );
}

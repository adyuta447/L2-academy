/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import Link from 'next/link';
import { PanelHeading } from '@/components/molecules/panel-heading';
import { PostCard } from '@/components/molecules/post-card';
import { blog, blogPost } from '@/routes';
import type { FeaturedPost } from '@/types/dashboard';

interface FeaturedPostsProps {
    posts: FeaturedPost[];
}

export function FeaturedPosts({ posts }: FeaturedPostsProps) {
    if (posts.length === 0) {
        return null;
    }

    return (
        <section aria-labelledby="featured-title" className="flex flex-col gap-5">
            <PanelHeading id="featured-title" title="From the blog" action={{ label: 'All articles', href: blog() }} />
            <div className="grid gap-4 lg:grid-cols-2 2xl:grid-cols-3">
                {posts.slice(0, 3).map((post) => (
                    <Link key={post.slug} prefetch href={blogPost(post.slug)} className="block transition-transform hover:-translate-y-1">
                        <PostCard post={post} sample={false} />
                    </Link>
                ))}
            </div>
        </section>
    );
}

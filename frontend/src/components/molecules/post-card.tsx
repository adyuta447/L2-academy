/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import Image from 'next/image';
interface PostCardProps {
    post: { title: string; excerpt: string; category: string; image: string; alt: string };
    sample?: boolean;
}

export function PostCard({ post, sample = true }: PostCardProps) {
    return (
        <article className="notch-2 px-outline grid grid-cols-[7.5rem_1fr] overflow-hidden bg-white sm:grid-cols-[10rem_1fr]">
            <div data-reveal="pixel" className="l2-photo h-full min-h-[8.5rem]">
                <Image src={post.image} alt={post.alt} fill sizes="160px" />
            </div>
            <div className="p-5">
                <p className="l2-pixel text-l2-royal">
                    {post.category}
                    {sample && <span className="ml-3 text-l2-muted">Sample</span>}
                </p>
                <h3 className="l2-title mt-2 text-lg font-extrabold">{post.title}</h3>
                <p className="mt-1 text-[0.9375rem] text-l2-muted">{post.excerpt}</p>
            </div>
        </article>
    );
}

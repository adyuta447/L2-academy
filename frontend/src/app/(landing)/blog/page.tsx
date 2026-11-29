import BlogPage from '@/components/pages/blog';
import { landingMetadata } from '@/lib/landing/landing-metadata';

export const metadata = landingMetadata('blog');

export default function Page() {
    return <BlogPage />;
}

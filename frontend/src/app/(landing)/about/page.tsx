import AboutPage from '@/components/pages/about';
import { landingMetadata } from '@/lib/landing/landing-metadata';

export const metadata = landingMetadata('about');

export default function Page() {
    return <AboutPage />;
}

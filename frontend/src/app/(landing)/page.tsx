import Welcome from '@/components/pages/welcome';
import { landingMetadata } from '@/lib/landing/landing-metadata';

export const metadata = landingMetadata('home');

export default function Page() {
    return <Welcome />;
}

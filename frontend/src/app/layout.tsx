import type { Metadata } from 'next';
import { AuthProvider } from '@/components/auth-provider';
import { Toaster } from '@/components/ui/sonner';
import { TooltipProvider } from '@/components/ui/tooltip';
import { getAuth } from '@/lib/auth';
import '@/styles/app.css';

export const metadata: Metadata = {
    metadataBase: new URL(process.env.APP_URL ?? 'http://localhost:3000'),
    title: { default: 'L2 Academy', template: '%s | L2 Academy' },
    icons: {
        icon: [{ url: '/favicon.ico', sizes: 'any' }, { url: '/favicon.svg', type: 'image/svg+xml' }],
        apple: '/apple-touch-icon.png',
    },
};

export default async function RootLayout({ children }: { children: React.ReactNode }) {
    const auth = await getAuth();

    return (
        <html lang="en">
            <body className="font-sans antialiased">
                <AuthProvider value={auth}>
                    <TooltipProvider delayDuration={0}>
                        {children}
                        <Toaster />
                    </TooltipProvider>
                </AuthProvider>
            </body>
        </html>
    );
}

import type { Metadata } from 'next';
import { cookies } from 'next/headers';
import { AuthProvider } from '@/components/auth-provider';
import { ThemeInitializer } from '@/components/theme-initializer';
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

const themeScript = `(function(){var a=document.cookie.match(/(?:^|; )appearance=([^;]+)/);a=a?a[1]:'system';if(a==='dark'||(a==='system'&&matchMedia('(prefers-color-scheme: dark)').matches)){document.documentElement.classList.add('dark')}})();`;

export default async function RootLayout({ children }: { children: React.ReactNode }) {
    const [auth, cookieStore] = await Promise.all([getAuth(), cookies()]);
    const isDark = cookieStore.get('appearance')?.value === 'dark';

    return (
        <html lang="id" className={isDark ? 'dark' : undefined} suppressHydrationWarning>
            <head>
                <script dangerouslySetInnerHTML={{ __html: themeScript }} />
            </head>
            <body className="font-sans antialiased">
                <AuthProvider value={auth}>
                    <TooltipProvider delayDuration={0}>
                        {children}
                        <Toaster />
                    </TooltipProvider>
                </AuthProvider>
                <ThemeInitializer />
            </body>
        </html>
    );
}

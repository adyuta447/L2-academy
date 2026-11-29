import { cn } from '@/lib/utils';

export default function AppLogoIcon({ className }: { className?: string }) {
    return <img src="/favicon.svg" alt="" width={32} height={32} className={cn('w-auto', className)} />;
}

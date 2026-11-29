import AppLogoIcon from '@/components/app-logo-icon';

export default function AppLogo() {
    const displayName = 'L2 Academy';

    return (
        <div className="flex items-center gap-2.5 group-data-[collapsible=icon]:justify-center">
            <AppLogoIcon className="size-8 shrink-0" />
            <div className="flex flex-col text-left group-data-[collapsible=icon]:hidden">
                <span className="text-sm font-bold tracking-tight text-slate-900 dark:text-white">
                    {displayName}
                </span>
                <span className="text-[11px] text-slate-500 dark:text-slate-400">
                    Language &amp; Logic
                </span>
            </div>
        </div>
    );
}

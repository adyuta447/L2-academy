import AppLogoIcon from "@/components/app-logo-icon";

export default function AppLogo() {
    const displayName = "L2 Academy";

    return (
        <div className="flex items-center gap-2.5 group-data-[collapsible=icon]:justify-center">
            <AppLogoIcon className="size-8 shrink-0" />
            <div className="flex flex-col text-left group-data-[collapsible=icon]:hidden">
                <span className="l2-title text-[0.9375rem] font-extrabold text-l2-indigo">
                    {displayName}
                </span>
                <span className="l2-pixel text-[0.625rem] text-l2-muted">
                    Language &amp; Logic
                </span>
            </div>
        </div>
    );
}

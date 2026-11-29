/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { PixelButton } from "@/components/atoms/pixel-button";

interface FormActionsProps {
    label: string;
    processing: boolean;
    saved?: boolean;
    variant?: "primary" | "danger";
}

export function FormActions({
    label,
    processing,
    saved = false,
    variant = "primary",
}: FormActionsProps) {
    return (
        <div className="flex flex-wrap items-center gap-4">
            <PixelButton type="submit" variant={variant} disabled={processing}>
                {processing ? "Saving" : label}
            </PixelButton>
            <p role="status" className="l2-pixel text-l2-royal">
                {saved ? "Saved" : ""}
            </p>
        </div>
    );
}

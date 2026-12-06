/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Cta } from '@/components/atoms/cta';
import { FormActions } from '@/components/molecules/form-actions';

interface EditorActionsProps {
    creating: boolean;
    noun: string;
    processing: boolean;
    cancelHref: string;
}

export function EditorActions({ creating, noun, processing, cancelHref }: EditorActionsProps) {
    return (
        <div className="flex flex-wrap items-center gap-4">
            <FormActions label={creating ? `Create ${noun}` : 'Save changes'} processing={processing} />
            <Cta href={cancelHref} variant="ghost">
                Cancel
            </Cta>
        </div>
    );
}

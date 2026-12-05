/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Notice } from '@/components/atoms/notice';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

interface BlankItemProps {
    id: number;
    prompt: string;
    label: string;
    value: string;
    onChange?: (value: string) => void;
    checked?: { correct: boolean; accepted: string[]; explanation: string };
}

export function BlankItem({ id, prompt, label, value, onChange, checked }: BlankItemProps) {
    const fieldId = `blank-${id}`;

    return (
        <div>
            <p id={`${fieldId}-prompt`} className="font-semibold">
                <span className="l2-pixel mr-2 text-l2-royal">{label}</span>
                {prompt}
            </p>
            <div className="l2-auth mt-3 grid max-w-md gap-2">
                <Label htmlFor={fieldId}>Your answer</Label>
                <Input id={fieldId} aria-describedby={`${fieldId}-prompt`} value={value} maxLength={500} autoComplete="off" autoCapitalize="none" spellCheck={false} readOnly={!!checked} onChange={(event) => onChange?.(event.target.value)} />
            </div>
            {checked && (
                <Notice className="mt-3 max-w-[68ch]">
                    <span className="l2-pixel mr-2 text-l2-royal">{checked.correct ? 'Correct' : `Answer: ${checked.accepted.join(' or ')}`}</span>
                    {checked.explanation}
                </Notice>
            )}
        </div>
    );
}

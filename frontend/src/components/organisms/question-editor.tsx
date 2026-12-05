/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
"use client";

import { useId, useState } from "react";
import InputError from "@/components/input-error";
import { PixelButton } from "@/components/atoms/pixel-button";
import { FormField } from "@/components/molecules/form-field";
import { SelectField } from "@/components/molecules/select-field";
import { Input } from "@/components/ui/input";
import { questionTypes } from "@/lib/admin/content";
import type { AdminQuestion, QuestionType } from "@/types/admin";

interface QuestionEditorProps {
    name: string;
    number: number;
    question: AdminQuestion;
    types: QuestionType[];
    withAudio?: boolean;
    optional?: boolean;
    errors: Record<string, string>;
    onRemove?: () => void;
}

const letters = ["A", "B", "C", "D", "E", "F"];

export function QuestionEditor({
    name,
    number,
    question,
    types,
    withAudio = false,
    optional = false,
    errors,
    onRemove,
}: QuestionEditorProps) {
    const titleId = useId();
    const [picked, setPicked] = useState(question.type);
    const type = types.includes(picked) ? picked : types[0];
    const id = name.replace(/\W+/g, "-");
    const path = name.replace(/\[(\w+)\]/g, ".$1");
    const error = (field: string) => errors[`${path}.${field}`];

    return (
        <section
            role="group"
            aria-labelledby={titleId}
            className="notch grid gap-5 bg-l2-alice p-4 sm:p-6"
        >
            <div className="flex items-center justify-between gap-3">
                <h3 id={titleId} className="l2-title text-lg font-extrabold">
                    Question {number}
                </h3>
                {onRemove && (
                    <PixelButton
                        variant="ghost"
                        size="sm"
                        onClick={onRemove}
                        aria-label={`Remove question ${number}`}
                    >
                        Remove
                    </PixelButton>
                )}
            </div>

            {types.length > 1 ? (
                <SelectField
                    label="Question type"
                    id={`${id}-type`}
                    name={`${name}[type]`}
                    value={type}
                    onChange={(event) =>
                        setPicked(event.target.value as QuestionType)
                    }
                    options={types.map((value) => ({
                        value,
                        label: questionTypes[value],
                    }))}
                    className="sm:max-w-xs"
                />
            ) : (
                <input type="hidden" name={`${name}[type]`} value={type} />
            )}

            <fieldset
                hidden={!withAudio}
                disabled={!withAudio}
                className="grid min-w-0 gap-5 sm:grid-cols-2"
            >
                <FormField
                    label="Audio link"
                    id={`${id}-audio`}
                    name={`${name}[audio_url]`}
                    defaultValue={question.audio_url}
                    error={error("audio_url")}
                    placeholder="/audio/listening-1.mp3"
                    hint="Learners can replay it as often as they need."
                />
                <FormField
                    label="Transcript"
                    id={`${id}-transcript`}
                    name={`${name}[transcript]`}
                    multiline
                    defaultValue={question.transcript}
                    error={error("transcript")}
                    hint="Shown with the explanation after answering."
                    className="sm:row-span-2"
                />
            </fieldset>

            <FormField
                label={type === "prompt" ? "Writing prompt" : "Question"}
                id={`${id}-prompt`}
                name={`${name}[prompt]`}
                multiline
                required={!optional}
                defaultValue={question.prompt}
                error={error("prompt")}
                hint={
                    type === "blank"
                        ? "Write ___ where the missing word goes."
                        : undefined
                }
            />

            <fieldset
                hidden={type !== "choice"}
                disabled={type !== "choice"}
                className="grid min-w-0 gap-3"
            >
                <legend className="mb-1 font-[family-name:var(--font-display)] text-[0.9375rem] font-bold">
                    Answer options
                </legend>
                <p className="-mt-1 text-[0.875rem] text-l2-muted">
                    Pick the circle next to the correct answer.
                </p>
                {letters
                    .slice(0, Math.max(4, question.options.length))
                    .map((letter, index) => (
                        <div
                            key={letter}
                            className="grid grid-cols-[auto_auto_minmax(0,1fr)] items-center gap-3"
                        >
                            <input
                                type="radio"
                                id={`${id}-correct-${index}`}
                                name={`${name}[correct]`}
                                value={index}
                                defaultChecked={question.correct === index}
                                aria-label={`Option ${letter} is correct`}
                                className="size-5 cursor-pointer accent-[var(--royal)]"
                            />
                            <span
                                aria-hidden
                                className="l2-display w-4 text-center"
                            >
                                {letter}
                            </span>
                            <Input
                                name={`${name}[options][${index}]`}
                                defaultValue={question.options[index] ?? ""}
                                required={!optional}
                                aria-label={`Option ${letter}`}
                            />
                        </div>
                    ))}
                <InputError message={error("options") ?? error("correct")} />
            </fieldset>

            <fieldset
                hidden={type !== "blank"}
                disabled={type !== "blank"}
                className="min-w-0"
            >
                <FormField
                    label="Accepted answers"
                    id={`${id}-answers`}
                    name={`${name}[answers]`}
                    multiline
                    required
                    defaultValue={question.answers.join("\n")}
                    error={error("answers")}
                    hint="One answer per line. Capital letters do not matter."
                />
            </fieldset>

            <FormField
                label={type === "prompt" ? "Model answer" : "Explanation"}
                id={`${id}-explanation`}
                name={`${name}[explanation]`}
                multiline
                defaultValue={question.explanation}
                error={error("explanation")}
                hint={
                    type === "prompt"
                        ? "Shown to the learner after they submit, with what a strong answer covers."
                        : "Why the answer is right. Learners see it after checking."
                }
            />
            <InputError message={errors[path]} />
        </section>
    );
}

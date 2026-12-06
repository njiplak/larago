import type { ComponentProps, ReactNode } from 'react';

import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Field, FieldError, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import { useFieldContext, useFormContext } from '@/hooks/form-context';

interface TextFieldProps extends Omit<ComponentProps<'input'>, 'name' | 'value' | 'onChange' | 'onBlur'> {
    label: string;
    corner?: ReactNode;
}

export function TextField({ label, corner, ...props }: TextFieldProps) {
    const field = useFieldContext<string>();
    const invalid = field.state.meta.isTouched && !field.state.meta.isValid;

    return (
        <Field data-invalid={invalid}>
            <div className="flex items-center justify-between gap-2">
                <FieldLabel htmlFor={field.name}>{label}</FieldLabel>
                {corner}
            </div>
            <Input
                id={field.name}
                name={field.name}
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(event) => field.handleChange(event.target.value)}
                aria-invalid={invalid}
                {...props}
            />
            {invalid && <FieldError errors={messages(field.state.meta.errors)} />}
        </Field>
    );
}

/** A number input whose value stays a number, or null while it's empty, so it posts as a JSON number. */
export function NumberField({ label }: { label: string }) {
    const field = useFieldContext<number | null>();
    const invalid = field.state.meta.isTouched && !field.state.meta.isValid;

    return (
        <Field data-invalid={invalid}>
            <FieldLabel htmlFor={field.name}>{label}</FieldLabel>
            <Input
                id={field.name}
                name={field.name}
                type="number"
                value={field.state.value ?? ''}
                onBlur={field.handleBlur}
                onChange={(event) => field.handleChange(event.target.value === '' ? null : Number(event.target.value))}
                aria-invalid={invalid}
            />
            {invalid && <FieldError errors={messages(field.state.meta.errors)} />}
        </Field>
    );
}

export function CheckboxField({ label }: { label: string }) {
    const field = useFieldContext<boolean>();

    return (
        <Field orientation="horizontal">
            <Checkbox
                id={field.name}
                name={field.name}
                checked={field.state.value}
                onCheckedChange={(checked) => field.handleChange(checked)}
            />
            <FieldLabel htmlFor={field.name} className="font-normal">
                {label}
            </FieldLabel>
        </Field>
    );
}

export function Form({ children, ...props }: Omit<ComponentProps<'form'>, 'onSubmit'>) {
    const form = useFormContext();

    return (
        <form
            noValidate
            onSubmit={(event) => {
                event.preventDefault();
                void form.handleSubmit();
            }}
            {...props}
        >
            {children}
        </form>
    );
}

export function SubmitButton({ children }: { children: ReactNode }) {
    const form = useFormContext();

    return (
        <form.Subscribe selector={(state) => state.isSubmitting}>
            {(isSubmitting) => (
                <Button type="submit" className="w-full" disabled={isSubmitting}>
                    {isSubmitting && <Spinner />}
                    {children}
                </Button>
            )}
        </form.Subscribe>
    );
}

// Zod reports issue objects while the server reports plain strings...
function messages(errors: unknown[]) {
    return errors.map((error) => (typeof error === 'string' ? { message: error } : (error as { message?: string })));
}

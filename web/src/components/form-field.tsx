import type * as React from "react";
import { Field, FieldDescription, FieldLabel } from "@/components/ui/field";

/**
 * A labelled form field with an optional hint. Without htmlFor the label
 * wraps the control, which associates them implicitly.
 */
export function FormField({
  label,
  htmlFor,
  hint,
  className,
  children,
}: {
  label: React.ReactNode;
  htmlFor?: string;
  hint?: React.ReactNode;
  className?: string;
  children: React.ReactNode;
}) {
  return (
    <Field className={className}>
      {htmlFor ? (
        <>
          <FieldLabel htmlFor={htmlFor}>{label}</FieldLabel>
          {children}
        </>
      ) : (
        <FieldLabel className="flex-col items-stretch">
          <span>{label}</span>
          {children}
        </FieldLabel>
      )}
      {hint ? <FieldDescription className="text-xs">{hint}</FieldDescription> : null}
    </Field>
  );
}

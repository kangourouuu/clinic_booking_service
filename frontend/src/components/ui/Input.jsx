import React, { useId } from 'react'
import { AlertCircle } from 'lucide-react'
import { cn } from '../../utils/helpers'

const controlClasses = (error, className) =>
    cn(
        'min-h-touch w-full rounded-md border border-line bg-surface px-4 py-2.5 text-ink placeholder-gray-500',
        'transition-colors duration-base focus:border-brand focus:outline-none focus:ring-2 focus:ring-focus',
        'disabled:cursor-not-allowed disabled:bg-gray-100 disabled:text-gray-500',
        error && 'border-error-600 focus:border-error-600',
        className
    )

const Field = ({ id, label, required, error, children }) => (
    <div className="space-y-1.5">
        {label && (
            <label htmlFor={id} className="block text-sm font-medium text-gray-700">
                {label}
                {required && <span className="ml-1 text-error-600" aria-hidden="true">*</span>}
            </label>
        )}
        {children}
        {error && (
            <p id={`${id}-error`} role="alert" className="flex items-center gap-1 text-sm text-error-700">
                <AlertCircle className="h-4 w-4 shrink-0" aria-hidden="true" />
                {error}
            </p>
        )}
    </div>
)

const fieldProps = (id, error, required) => ({
    id,
    required,
    'aria-invalid': error ? true : undefined,
    'aria-describedby': error ? `${id}-error` : undefined,
})

const Input = React.forwardRef(({ className, type = 'text', error, label, required, id, ...props }, ref) => {
    const generatedId = useId()
    const fieldId = id || generatedId
    return (
        <Field id={fieldId} label={label} required={required} error={error}>
            <input
                ref={ref}
                type={type}
                className={controlClasses(error, className)}
                {...fieldProps(fieldId, error, required)}
                {...props}
            />
        </Field>
    )
})

const Textarea = React.forwardRef(({ className, error, label, required, rows = 4, id, ...props }, ref) => {
    const generatedId = useId()
    const fieldId = id || generatedId
    return (
        <Field id={fieldId} label={label} required={required} error={error}>
            <textarea
                ref={ref}
                rows={rows}
                className={controlClasses(error, cn('resize-y', className))}
                {...fieldProps(fieldId, error, required)}
                {...props}
            />
        </Field>
    )
})

const Select = React.forwardRef(({ className, error, label, required, children, placeholder, id, ...props }, ref) => {
    const generatedId = useId()
    const fieldId = id || generatedId
    return (
        <Field id={fieldId} label={label} required={required} error={error}>
            <select
                ref={ref}
                className={controlClasses(error, className)}
                {...fieldProps(fieldId, error, required)}
                {...props}
            >
                {placeholder && <option value="">{placeholder}</option>}
                {children}
            </select>
        </Field>
    )
})

Input.displayName = 'Input'
Textarea.displayName = 'Textarea'
Select.displayName = 'Select'

export { Input, Textarea, Select }

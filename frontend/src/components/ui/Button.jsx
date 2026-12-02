import React from 'react'
import { cn } from '../../utils/helpers'

const Button = React.forwardRef(({
    className,
    variant = 'primary',
    size = 'md',
    children,
    disabled,
    loading,
    ...props
}, ref) => {
    const baseClasses = 'inline-flex min-h-touch items-center justify-center rounded-md font-semibold transition-colors duration-base ease-out focus-visible:outline focus-visible:outline-[3px] focus-visible:outline-offset-2 focus-visible:outline-focus disabled:cursor-not-allowed disabled:opacity-50'

    const variants = {
        primary: 'bg-brand text-on-brand hover:bg-brand-hover',
        secondary: 'border border-line bg-surface text-ink hover:bg-gray-100',
        outline: 'border border-brand text-primary-700 hover:bg-primary-50',
        ghost: 'text-gray-700 hover:bg-gray-100 hover:text-ink',
        danger: 'bg-error-600 text-white hover:bg-error-700',
        success: 'bg-success-600 text-white hover:bg-success-700',
        teal: 'bg-teal-600 text-white hover:bg-teal-700',
    }

    const sizes = {
        sm: 'px-3 py-2 text-sm',
        md: 'px-5 py-2.5 text-sm',
        lg: 'px-6 py-3 text-base',
        xl: 'px-8 py-4 text-lg',
    }

    return (
        <button
            ref={ref}
            className={cn(
                baseClasses,
                variants[variant],
                sizes[size],
                loading && 'cursor-wait',
                className
            )}
            disabled={disabled || loading}
            aria-busy={loading || undefined}
            {...props}
        >
            {loading && (
                <svg
                    className="animate-spin -ml-1 mr-2 h-4 w-4"
                    xmlns="http://www.w3.org/2000/svg"
                    fill="none"
                    viewBox="0 0 24 24"
                >
                    <circle
                        className="opacity-25"
                        cx="12"
                        cy="12"
                        r="10"
                        stroke="currentColor"
                        strokeWidth="4"
                    />
                    <path
                        className="opacity-75"
                        fill="currentColor"
                        d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                    />
                </svg>
            )}
            {children}
        </button>
    )
})

Button.displayName = 'Button'

export default Button

import React from 'react'
import { cn } from '../../utils/helpers'

const Card = React.forwardRef(({ className, variant = 'default', children, ...props }, ref) => {
    const variants = {
        default: 'bg-surface border border-line shadow-elevation-1',
        medical: 'bg-surface border border-line shadow-elevation-1',
        hover: 'bg-surface border border-line shadow-elevation-1 hover:shadow-elevation-2 cursor-pointer transition-shadow duration-base ease-out',
        glass: 'glass-medical',
    }

    return (
        <div
            ref={ref}
            className={cn(
                'rounded-lg',
                variants[variant],
                className
            )}
            {...props}
        >
            {children}
        </div>
    )
})

const CardHeader = React.forwardRef(({ className, children, ...props }, ref) => (
    <div
        ref={ref}
        className={cn('p-6 pb-4', className)}
        {...props}
    >
        {children}
    </div>
))

const CardTitle = React.forwardRef(({ className, children, ...props }, ref) => (
    <h3
        ref={ref}
        className={cn(
            'text-xl font-semibold leading-none tracking-tight text-ink font-display',
            className
        )}
        {...props}
    >
        {children}
    </h3>
))

const CardDescription = React.forwardRef(({ className, children, ...props }, ref) => (
    <p
        ref={ref}
        className={cn('text-sm text-ink-muted mt-2', className)}
        {...props}
    >
        {children}
    </p>
))

const CardContent = React.forwardRef(({ className, children, ...props }, ref) => (
    <div
        ref={ref}
        className={cn('p-6 pt-0', className)}
        {...props}
    >
        {children}
    </div>
))

const CardFooter = React.forwardRef(({ className, children, ...props }, ref) => (
    <div
        ref={ref}
        className={cn('flex items-center p-6 pt-0', className)}
        {...props}
    >
        {children}
    </div>
))

Card.displayName = 'Card'
CardHeader.displayName = 'CardHeader'
CardTitle.displayName = 'CardTitle'
CardDescription.displayName = 'CardDescription'
CardContent.displayName = 'CardContent'
CardFooter.displayName = 'CardFooter'

export { Card, CardHeader, CardTitle, CardDescription, CardContent, CardFooter }

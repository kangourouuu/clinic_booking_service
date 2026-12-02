const channel = (name) => `rgb(var(--${name}) / <alpha-value>)`
const scale = (name) =>
    Object.fromEntries(
        [50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950].map((step) => [step, channel(`${name}-${step}`)])
    )

const neutral = scale('neutral')

/** @type {import('tailwindcss').Config} */
export default {
    content: ['./index.html', './src/**/*.{js,jsx}'],
    theme: {
        extend: {
            colors: {
                primary: scale('primary'),
                teal: scale('teal'),
                success: scale('success'),
                warning: scale('warning'),
                error: scale('error'),
                gray: neutral,
                slate: neutral,
                canvas: channel('canvas'),
                surface: channel('surface'),
                'surface-raised': channel('surface-raised'),
                ink: channel('ink'),
                'ink-muted': channel('ink-muted'),
                line: channel('line'),
                brand: channel('brand'),
                'brand-hover': channel('brand-hover'),
                'on-brand': channel('on-brand'),
                focus: channel('focus-ring'),
            },
            fontFamily: {
                sans: ['var(--font-sans)'],
                medical: ['var(--font-display)'],
                display: ['var(--font-display)'],
            },
            fontSize: {
                xs: ['var(--text-xs)', { lineHeight: 'var(--leading-body)' }],
                sm: ['var(--text-sm)', { lineHeight: 'var(--leading-body)' }],
                base: ['var(--text-base)', { lineHeight: 'var(--leading-body)' }],
                lg: ['var(--text-lg)', { lineHeight: 'var(--leading-body)' }],
                xl: ['var(--text-xl)', { lineHeight: 'var(--leading-tight)' }],
                '2xl': ['var(--text-2xl)', { lineHeight: 'var(--leading-tight)' }],
                '3xl': ['var(--text-3xl)', { lineHeight: 'var(--leading-tight)' }],
                '4xl': ['var(--text-4xl)', { lineHeight: 'var(--leading-tight)' }],
                '5xl': ['var(--text-5xl)', { lineHeight: 'var(--leading-tight)' }],
                board: ['var(--text-board)', { lineHeight: '1' }],
            },
            borderRadius: {
                sm: 'var(--radius-sm)',
                md: 'var(--radius-md)',
                lg: 'var(--radius-lg)',
                medical: 'var(--radius-md)',
                'medical-lg': 'var(--radius-lg)',
            },
            boxShadow: {
                'elevation-1': 'var(--shadow-1)',
                'elevation-2': 'var(--shadow-2)',
                'elevation-3': 'var(--shadow-3)',
                soft: 'var(--shadow-1)',
                'soft-lg': 'var(--shadow-2)',
                medical: 'var(--shadow-1)',
                'medical-lg': 'var(--shadow-2)',
                'medical-xl': 'var(--shadow-3)',
            },
            spacing: {
                gutter: 'var(--space-gutter)',
                'gutter-lg': 'var(--space-gutter-lg)',
                section: 'var(--space-section)',
                touch: 'var(--touch-target)',
            },
            minHeight: { touch: 'var(--touch-target)' },
            minWidth: { touch: 'var(--touch-target)' },
            maxWidth: { container: 'var(--container-max)' },
            transitionDuration: {
                fast: 'var(--duration-fast)',
                base: 'var(--duration-base)',
                slow: 'var(--duration-slow)',
            },
            transitionTimingFunction: { out: 'var(--ease-out)' },
            backgroundImage: {
                'medical-hero': 'linear-gradient(135deg, rgb(var(--primary-50)) 0%, rgb(var(--primary-100)) 100%)',
                'medical-pattern': 'none',
            },
        },
    },
    plugins: [],
}

import { useState } from 'react'
import { Link } from 'react-router-dom'
import { Eye, EyeOff, Heart, Lock, Phone } from 'lucide-react'
import Layout from '../layout/Layout'
import Button from '../ui/Button'
import { Input } from '../ui/Input'

const IconInput = ({ icon: Icon, trailing, ...props }) => (
    <div className="relative">
        <Icon className="pointer-events-none absolute bottom-[0.8rem] left-3 h-5 w-5 text-ink-muted" aria-hidden="true" />
        <Input className={trailing ? 'pl-10 pr-12' : 'pl-10'} {...props} />
        {trailing}
    </div>
)

const CredentialLoginForm = ({ title, subtitle, onSubmit, submitting, footer }) => {
    const [credentials, setCredentials] = useState({ phone_number: '', password: '' })
    const [showPassword, setShowPassword] = useState(false)

    const handleChange = (event) => {
        const { name, value } = event.target
        setCredentials((previous) => ({ ...previous, [name]: value }))
    }

    const handleSubmit = (event) => {
        event.preventDefault()
        onSubmit(credentials)
    }

    const toggle = (
        <button
            type="button"
            onClick={() => setShowPassword((value) => !value)}
            aria-label={showPassword ? 'Ẩn mật khẩu' : 'Hiện mật khẩu'}
            aria-pressed={showPassword}
            className="absolute bottom-0 right-0 flex min-h-touch min-w-touch items-center justify-center rounded-md text-ink-muted hover:text-ink"
        >
            {showPassword ? <EyeOff className="h-5 w-5" aria-hidden="true" /> : <Eye className="h-5 w-5" aria-hidden="true" />}
        </button>
    )

    return (
        <Layout>
            <div className="flex justify-center bg-medical-hero px-gutter py-section">
                <div className="w-full max-w-md">
                    <div className="mb-6 text-center">
                        <Link to="/" className="mb-4 inline-flex items-center gap-2 rounded-md">
                            <span className="rounded-lg bg-brand p-2 text-on-brand">
                                <Heart className="h-7 w-7" aria-hidden="true" />
                            </span>
                            <span className="font-display text-2xl font-bold text-ink">MediCare</span>
                        </Link>
                    </div>
                    <div className="card sm:p-8">
                        <h1 className="text-center text-2xl font-bold">{title}</h1>
                        <p className="mb-6 mt-2 text-center text-ink-muted">{subtitle}</p>
                        <form onSubmit={handleSubmit} className="space-y-5">
                            <IconInput
                                icon={Phone}
                                name="phone_number"
                                type="tel"
                                label="Số điện thoại"
                                autoComplete="tel"
                                inputMode="tel"
                                placeholder="Nhập số điện thoại của bạn"
                                value={credentials.phone_number}
                                onChange={handleChange}
                                required
                            />
                            <IconInput
                                icon={Lock}
                                name="password"
                                type={showPassword ? 'text' : 'password'}
                                label="Mật khẩu"
                                autoComplete="current-password"
                                placeholder="Nhập mật khẩu"
                                value={credentials.password}
                                onChange={handleChange}
                                required
                                trailing={toggle}
                            />
                            <Button type="submit" loading={submitting} className="w-full">
                                {submitting ? 'Đang đăng nhập...' : 'Đăng nhập'}
                            </Button>
                        </form>
                        {footer && <div className="mt-6 space-y-2 text-center text-sm text-ink-muted">{footer}</div>}
                    </div>
                </div>
            </div>
        </Layout>
    )
}

export default CredentialLoginForm

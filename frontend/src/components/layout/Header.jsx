import { useState } from 'react'
import { Link, useNavigate, useLocation } from 'react-router-dom'
import { Heart, Menu, X, Phone, Mail, MapPin } from 'lucide-react'
import { useAuth } from '../../context/auth-context'
import Button from '../ui/Button'
import HeaderUserMenu from './header-user-menu'
import { getNavigationForRole } from './nav-items'
import { cn } from '../../utils/helpers'

const Header = () => {
    const [isMenuOpen, setIsMenuOpen] = useState(false)
    const { user, role, isAuthenticated, logout } = useAuth()
    const navigate = useNavigate()
    const location = useLocation()

    const handleLogout = async () => {
        await logout()
        navigate('/')
    }

    const navigation = getNavigationForRole(isAuthenticated, role)
    const isActive = (path) => location.pathname === path

    const goTo = (path) => {
        navigate(path)
        setIsMenuOpen(false)
    }

    return (
        <header className="sticky top-0 z-50 border-b border-line bg-surface">
            <div className="hidden border-b border-primary-100 bg-primary-50 sm:block">
                <div className="page-container flex items-center justify-between py-2 text-sm text-primary-800">
                    <div className="flex items-center gap-6">
                        <span className="flex items-center gap-2"><Phone className="h-3.5 w-3.5" aria-hidden="true" />1900 1234</span>
                        <span className="flex items-center gap-2"><Mail className="h-3.5 w-3.5" aria-hidden="true" />info@medicare.vn</span>
                        <span className="hidden items-center gap-2 lg:flex"><MapPin className="h-3.5 w-3.5" aria-hidden="true" />123 Nguyễn Văn Cừ, Q1, TP.HCM</span>
                    </div>
                    <span className="hidden md:inline">Giờ làm việc: 7:00 - 21:00 (T2-CN)</span>
                </div>
            </div>

            <div className="page-container flex items-center justify-between gap-3 py-3">
                <Link to="/" className="flex items-center gap-3 rounded-md">
                    <span className="rounded-lg bg-brand p-2 text-on-brand">
                        <Heart className="h-6 w-6" aria-hidden="true" />
                    </span>
                    <span>
                        <span className="block font-display text-xl font-bold leading-none text-ink">MediCare</span>
                        <span className="hidden text-sm text-ink-muted sm:block">Professional Healthcare</span>
                    </span>
                </Link>

                <nav aria-label="Điều hướng chính" className="hidden items-center gap-6 lg:flex">
                    {navigation.map((item) => (
                        <Link
                            key={item.name}
                            to={item.href}
                            aria-current={isActive(item.href) ? 'page' : undefined}
                            className={cn(
                                'flex min-h-touch items-center border-b-2 text-sm font-medium transition-colors duration-base',
                                isActive(item.href)
                                    ? 'border-brand text-primary-700'
                                    : 'border-transparent text-gray-700 hover:text-primary-700'
                            )}
                        >
                            {item.name}
                        </Link>
                    ))}
                </nav>

                <div className="flex items-center gap-2">
                    {isAuthenticated ? (
                        <HeaderUserMenu user={user} role={role} onLogout={handleLogout} />
                    ) : (
                        <>
                            <Button variant="ghost" size="sm" onClick={() => goTo('/patient/login')} className="hidden sm:inline-flex">
                                Đăng nhập
                            </Button>
                            <Button size="sm" onClick={() => goTo('/auth/register')}>Đăng ký</Button>
                        </>
                    )}
                    <button
                        type="button"
                        onClick={() => setIsMenuOpen((value) => !value)}
                        aria-expanded={isMenuOpen}
                        aria-controls="mobile-nav"
                        aria-label={isMenuOpen ? 'Đóng menu' : 'Mở menu'}
                        className="flex min-h-touch min-w-touch items-center justify-center rounded-md text-gray-700 hover:bg-gray-100 lg:hidden"
                    >
                        {isMenuOpen ? <X className="h-6 w-6" aria-hidden="true" /> : <Menu className="h-6 w-6" aria-hidden="true" />}
                    </button>
                </div>
            </div>

            {isMenuOpen && (
                <nav id="mobile-nav" aria-label="Điều hướng di động" className="border-t border-line bg-surface lg:hidden">
                    <div className="page-container flex flex-col py-2">
                        {navigation.map((item) => (
                            <Link
                                key={item.name}
                                to={item.href}
                                aria-current={isActive(item.href) ? 'page' : undefined}
                                onClick={() => setIsMenuOpen(false)}
                                className={cn(
                                    'flex min-h-touch items-center text-base font-medium',
                                    isActive(item.href) ? 'text-primary-700' : 'text-gray-700'
                                )}
                            >
                                {item.name}
                            </Link>
                        ))}
                        {!isAuthenticated && (
                            <Button variant="secondary" onClick={() => goTo('/patient/login')} className="my-2 sm:hidden">
                                Đăng nhập
                            </Button>
                        )}
                    </div>
                </nav>
            )}
        </header>
    )
}

export default Header

import { useEffect, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { LogOut, Settings, User } from 'lucide-react'

const roleLabels = { patient: 'Bệnh nhân', nurse: 'Điều dưỡng', doctor: 'Bác sĩ', admin: 'Quản trị' }

const HeaderUserMenu = ({ user, role, onLogout }) => {
    const [open, setOpen] = useState(false)
    const containerRef = useRef(null)

    useEffect(() => {
        if (!open) return undefined
        const close = (event) => {
            if (event.type === 'keydown' && event.key !== 'Escape') return
            if (event.type === 'mousedown' && containerRef.current?.contains(event.target)) return
            setOpen(false)
        }
        document.addEventListener('mousedown', close)
        document.addEventListener('keydown', close)
        return () => {
            document.removeEventListener('mousedown', close)
            document.removeEventListener('keydown', close)
        }
    }, [open])

    return (
        <div className="relative" ref={containerRef}>
            <button
                type="button"
                aria-haspopup="menu"
                aria-expanded={open}
                onClick={() => setOpen((value) => !value)}
                className="flex min-h-touch items-center gap-2 rounded-md px-2 hover:bg-gray-100"
            >
                <span className="flex h-8 w-8 items-center justify-center rounded-full bg-primary-100 text-primary-700">
                    <User className="h-4 w-4" aria-hidden="true" />
                </span>
                <span className="hidden text-left md:block">
                    <span className="block text-sm font-medium text-ink">{user?.full_name || user?.name}</span>
                    <span className="block text-xs text-ink-muted">{roleLabels[role] || role}</span>
                </span>
            </button>
            {open && (
                <div role="menu" className="absolute right-0 z-50 mt-2 w-56 rounded-lg border border-line bg-surface-raised py-1 shadow-elevation-2">
                    {role && role !== 'admin' && (
                        <Link
                            role="menuitem"
                            to={`/${role}/profile`}
                            onClick={() => setOpen(false)}
                            className="flex min-h-touch items-center gap-3 px-4 text-sm text-gray-700 hover:bg-gray-100"
                        >
                            <Settings className="h-4 w-4" aria-hidden="true" />
                            Hồ sơ cá nhân
                        </Link>
                    )}
                    <button
                        type="button"
                        role="menuitem"
                        onClick={onLogout}
                        className="flex min-h-touch w-full items-center gap-3 px-4 text-sm text-error-700 hover:bg-error-50"
                    >
                        <LogOut className="h-4 w-4" aria-hidden="true" />
                        Đăng xuất
                    </button>
                </div>
            )}
        </div>
    )
}

export default HeaderUserMenu

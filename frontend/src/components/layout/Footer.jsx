import { Link } from 'react-router-dom'
import { Heart, Phone, Mail, MapPin, Facebook, Twitter, Instagram, Youtube } from 'lucide-react'

const footerColumns = [
    {
        title: 'Dịch vụ',
        links: [
            { name: 'Khám tổng quát', href: '/services/general' },
            { name: 'Khám chuyên khoa', href: '/services/specialist' },
            { name: 'Xét nghiệm', href: '/services/lab' },
            { name: 'Chẩn đoán hình ảnh', href: '/services/imaging' },
        ],
    },
    {
        title: 'Công ty',
        links: [
            { name: 'Về chúng tôi', href: '/about' },
            { name: 'Đội ngũ bác sĩ', href: '/doctors' },
            { name: 'Tin tức', href: '/news' },
            { name: 'Tuyển dụng', href: '/careers' },
        ],
    },
    {
        title: 'Hỗ trợ',
        links: [
            { name: 'Hỗ trợ khách hàng', href: '/support' },
            { name: 'Hướng dẫn đặt lịch', href: '/guide' },
            { name: 'Câu hỏi thường gặp', href: '/faq' },
            { name: 'Chính sách bảo mật', href: '/privacy' },
        ],
    },
]

const legalLinks = [
    { name: 'Điều khoản sử dụng', href: '/terms' },
    { name: 'Chính sách bảo mật', href: '/privacy' },
    { name: 'Chính sách Cookie', href: '/cookies' },
]

const socialLinks = [
    { icon: Facebook, href: '#', label: 'Facebook' },
    { icon: Twitter, href: '#', label: 'Twitter' },
    { icon: Instagram, href: '#', label: 'Instagram' },
    { icon: Youtube, href: '#', label: 'Youtube' },
]

const contactItems = [
    { icon: Phone, text: '1900 1234' },
    { icon: Mail, text: 'info@medicare.vn' },
    { icon: MapPin, text: '123 Nguyễn Văn Cừ, Q1, TP.HCM' },
]

const footerLinkClass = 'inline-flex min-h-touch items-center text-sm text-ink-muted hover:text-primary-700 hover:underline'

const Footer = () => (
    <footer className="border-t border-line bg-surface">
        <div className="page-container py-section">
            <div className="grid grid-cols-2 gap-x-4 gap-y-8 lg:grid-cols-4">
                <div className="col-span-2 space-y-4 lg:col-span-1">
                    <Link to="/" className="flex items-center gap-3">
                        <span className="rounded-lg bg-brand p-2 text-on-brand">
                            <Heart className="h-6 w-6" aria-hidden="true" />
                        </span>
                        <span className="font-display text-xl font-bold text-ink">MediCare</span>
                    </Link>
                    <p className="text-sm text-ink-muted">
                        Chúng tôi cam kết mang đến dịch vụ chăm sóc sức khỏe chất lượng cao
                        với đội ngũ bác sĩ giàu kinh nghiệm và trang thiết bị hiện đại.
                    </p>
                    <ul className="space-y-2">
                        {contactItems.map(({ icon: Icon, text }) => (
                            <li key={text} className="flex items-center gap-3 text-sm text-ink-muted">
                                <Icon className="h-4 w-4 shrink-0 text-primary-700" aria-hidden="true" />
                                {text}
                            </li>
                        ))}
                    </ul>
                    <div className="flex gap-2">
                        {socialLinks.map(({ icon: Icon, href, label }) => (
                            <a
                                key={label}
                                href={href}
                                aria-label={label}
                                className="flex min-h-touch min-w-touch items-center justify-center rounded-md border border-line text-ink-muted hover:bg-gray-100 hover:text-primary-700"
                            >
                                <Icon className="h-4 w-4" aria-hidden="true" />
                            </a>
                        ))}
                    </div>
                </div>

                {footerColumns.map((column) => (
                    <nav key={column.title} aria-label={column.title}>
                        <h2 className="mb-2 text-base font-semibold text-ink">{column.title}</h2>
                        <ul>
                            {column.links.map((link) => (
                                <li key={link.name}>
                                    <Link to={link.href} className={footerLinkClass}>{link.name}</Link>
                                </li>
                            ))}
                        </ul>
                    </nav>
                ))}
            </div>
        </div>

        <div className="border-t border-line">
            <div className="page-container flex flex-col items-center justify-between gap-2 py-4 md:flex-row">
                <p className="text-sm text-ink-muted">© {new Date().getFullYear()} MediCare. Tất cả quyền được bảo lưu.</p>
                <div className="flex flex-wrap justify-center gap-x-6">
                    {legalLinks.map((link) => (
                        <Link key={link.name} to={link.href} className={footerLinkClass}>{link.name}</Link>
                    ))}
                </div>
            </div>
        </div>
    </footer>
)

export default Footer

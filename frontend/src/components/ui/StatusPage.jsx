import { Link } from 'react-router-dom'
import { ArrowLeft, Home } from 'lucide-react'
import Layout from '../layout/Layout'

const StatusPage = ({ icon: Icon, iconClassName, code, title, message }) => (
    <Layout>
        <div className="flex justify-center bg-medical-hero px-gutter py-section">
            <div className="w-full max-w-md text-center">
                <Icon className={`mx-auto mb-4 h-20 w-20 ${iconClassName}`} aria-hidden="true" />
                <h1 className="mb-2 text-6xl font-bold">{code}</h1>
                <h2 className="mb-2 text-2xl font-semibold text-gray-700">{title}</h2>
                <p className="mb-8 text-ink-muted">{message}</p>
                <div className="flex flex-col gap-3">
                    <Link to="/" className="btn-primary w-full">
                        <Home className="h-4 w-4" aria-hidden="true" />
                        Về trang chủ
                    </Link>
                    <button type="button" onClick={() => window.history.back()} className="btn-secondary w-full">
                        <ArrowLeft className="h-4 w-4" aria-hidden="true" />
                        Quay lại trang trước
                    </button>
                </div>
            </div>
        </div>
    </Layout>
)

export default StatusPage

import Header from './Header'
import Footer from './Footer'
import { Loading } from '../ui/Loading'
import TestModePanel from '../ui/TestModePanel'
import { useAuth } from '../../context/auth-context'

const Layout = ({ children }) => {
    const { loading } = useAuth()

    if (loading) {
        return (
            <div className="flex min-h-screen items-center justify-center bg-canvas">
                <Loading size="lg" text="Đang tải..." />
            </div>
        )
    }

    return (
        <div className="flex min-h-screen flex-col bg-canvas">
            <a href="#main-content" className="skip-link">Bỏ qua điều hướng</a>
            <Header />
            <main id="main-content" className="flex-1">
                {children}
            </main>
            <Footer />
            <TestModePanel />
        </div>
    )
}

export default Layout

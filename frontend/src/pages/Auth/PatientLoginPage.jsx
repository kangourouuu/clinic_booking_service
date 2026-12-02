import { useState } from 'react'
import { Link, useNavigate, useLocation } from 'react-router-dom'
import { useAuth } from '../../context/auth-context'
import { authService } from '../../services/apiServices'
import CredentialLoginForm from '../../components/auth/credential-login-form'
import toast from 'react-hot-toast'

const PatientLoginPage = () => {
    const [submitting, setSubmitting] = useState(false)
    const { login } = useAuth()
    const navigate = useNavigate()
    const location = useLocation()

    const from = location.state?.from?.pathname || '/patient/dashboard'

    const handleLogin = async ({ phone_number, password }) => {
        setSubmitting(true)
        try {
            const response = await authService.loginPatient({ phone_number, password })
            const { user, token } = response || {}
            if (!user || !token) {
                throw new Error('Invalid login response')
            }
            await login(user, token, 'patient')
            toast.success('Đăng nhập thành công!')
            navigate(from, { replace: true })
        } catch (error) {
            console.error('Login error:', error)
            toast.error(error.response?.data?.message || 'Đăng nhập thất bại')
        } finally {
            setSubmitting(false)
        }
    }

    return (
        <CredentialLoginForm
            title="Đăng Nhập Bệnh Nhân"
            subtitle="Đăng nhập để truy cập hệ thống quản lý sức khỏe"
            onSubmit={handleLogin}
            submitting={submitting}
            footer={
                <>
                    <p><Link to="/auth/forgot-password" className="link-medical">Quên mật khẩu?</Link></p>
                    <p>Chưa có tài khoản? <Link to="/auth/register" className="link-medical">Đăng ký ngay</Link></p>
                </>
            }
        />
    )
}

export default PatientLoginPage

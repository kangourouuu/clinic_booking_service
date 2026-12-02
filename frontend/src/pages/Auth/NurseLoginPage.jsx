import { useState } from 'react'
import { useNavigate, useLocation } from 'react-router-dom'
import { useAuth } from '../../context/auth-context'
import { authService } from '../../services/apiServices'
import CredentialLoginForm from '../../components/auth/credential-login-form'
import toast from 'react-hot-toast'

const NurseLoginPage = () => {
    const [submitting, setSubmitting] = useState(false)
    const { login } = useAuth()
    const navigate = useNavigate()
    const location = useLocation()

    const from = location.state?.from?.pathname || '/nurse/dashboard'

    const handleLogin = async ({ phone_number, password }) => {
        setSubmitting(true)
        try {
            const response = await authService.loginNurse({ phone_number, password })
            const { user, token } = response.data
            if (!user || !token) {
                throw new Error('Invalid login response')
            }
            await login(user, token, 'nurse')
            toast.success('Đăng nhập thành công!')
            navigate(from, { replace: true })
        } catch (error) {
            console.error('Login error:', error)
            toast.error(error.response?.data?.message || 'Đăng nhập thất bại. Vui lòng thử lại.')
        } finally {
            setSubmitting(false)
        }
    }

    return (
        <CredentialLoginForm
            title="Đăng nhập Y tá"
            subtitle="Chào mừng đội ngũ y tá trở lại"
            onSubmit={handleLogin}
            submitting={submitting}

        />
    )
}

export default NurseLoginPage

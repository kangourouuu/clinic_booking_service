import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../../context/auth-context'
import { authService } from '../../services/apiServices'
import Button from '../../components/ui/Button'
import { Input } from '../../components/ui/Input'
import toast from 'react-hot-toast'

const AdminLoginPage = () => {
    const [username, setUsername] = useState('')
    const [password, setPassword] = useState('')
    const [loading, setLoading] = useState(false)
    const { login } = useAuth()
    const navigate = useNavigate()

    const handleLogin = async (event) => {
        event.preventDefault()
        setLoading(true)
        try {
            const response = await authService.loginAdmin({ username, password })
            const { user, token } = response.data

            if (user && token) {
                await login(user, token, 'admin')
                toast.success('Admin login successful!')
                navigate('/admin/dashboard')
            } else {
                throw new Error('Invalid login response')
            }
        } catch (err) {
            toast.error(err.response?.data?.message || 'Invalid credentials. Please try again.')
            console.error('Admin login failed', err)
        } finally {
            setLoading(false)
        }
    }

    return (
        <main className="flex min-h-screen items-center justify-center bg-canvas px-gutter py-section">
            <div className="card w-full max-w-md sm:p-8">
                <h1 className="mb-6 text-center text-2xl font-bold">Admin Login</h1>
                <form onSubmit={handleLogin} className="space-y-5">
                    <Input
                        label="Username"
                        value={username}
                        onChange={(event) => setUsername(event.target.value)}
                        autoComplete="username"
                        required
                    />
                    <Input
                        label="Password"
                        type="password"
                        value={password}
                        onChange={(event) => setPassword(event.target.value)}
                        autoComplete="current-password"
                        required
                    />
                    <Button type="submit" loading={loading} className="w-full">
                        {loading ? 'Logging in...' : 'Login'}
                    </Button>
                </form>
            </div>
        </main>
    )
}

export default AdminLoginPage

import axios from 'axios'
import toast from 'react-hot-toast'
import { setAuthCookie, clearAuthCookie } from '../utils/auth-cookie'

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || '/api'

const api = axios.create({
    baseURL: API_BASE_URL,
    headers: {
        'Content-Type': 'application/json',
    },
    withCredentials: true,
})

let authToken = null

export const setAuthToken = (token) => {
    authToken = token
    if (token) {
        setAuthCookie('clinic_token', token)
    } else {
        clearAuthCookie('clinic_token')
    }
}

api.interceptors.request.use(
    (config) => {
        const token = authToken || localStorage.getItem('clinic_token')
        if (token) {
            config.headers.Authorization = `Bearer ${token}`
            setAuthCookie('clinic_token', token)
        }
        return config
    },
    (error) => Promise.reject(error)
)

api.interceptors.response.use(
    (response) => response,
    (error) => {
        if (error.response?.status === 401) {
            setAuthToken(null)
            localStorage.removeItem('clinic_token')
            localStorage.removeItem('clinic_user')
            localStorage.removeItem('clinic_role')
            toast.error('Session expired. Please login again.')

            if (!window.location.pathname.endsWith('/login')) {
                const segment = window.location.pathname.split('/')[1]
                const loginPath = ['nurse', 'doctor', 'admin'].includes(segment)
                    ? `/${segment}/login`
                    : '/patient/login'
                window.location.href = loginPath
            }
        }

        if (error.response?.status >= 500) {
            toast.error('Server error. Please try again later.')
        }

        return Promise.reject(error)
    }
)

export default api

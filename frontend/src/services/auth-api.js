import api from './api'

export const authService = {
    loginPatient: async (credentials) => {
        const response = await api.post('/v1/auth/login/patient', credentials)
        return response.data
    },

    registerPatient: async (userData) => {
        const config = {}
        if (userData instanceof FormData) {
            config.headers = { 'Content-Type': 'multipart/form-data' }
        }
        const response = await api.post('/v1/auth/register', userData, config)
        return response.data
    },

    loginNurse: async (credentials) => {
        const response = await api.post('/v1/auth/login/nurse', credentials)
        return response.data
    },

    loginDoctor: async (credentials) => {
        const response = await api.post('/v1/auth/login/doctor', credentials)
        return response.data
    },

    loginAdmin: async (credentials) => {
        const response = await api.post('/v1/auth/login/admin', credentials)
        return response.data
    },
}

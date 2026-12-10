import api from './api'

export const nurseService = {
    getProfile: async () => {
        const response = await api.get('/nurse/profile')
        return response.data
    },

    updateProfile: async (nurseId, profileData) => {
        const response = await api.put(`/nurse/${nurseId}`, profileData)
        return response.data
    },

    markCompleteQueue: async (queueId) => {
        const response = await api.delete(`/v1/queues/${queueId}/complete`)
        return response.data
    },
}

export const doctorService = {
    getProfile: async () => {
        const response = await api.get('/doctor/profile')
        return response.data
    },

    updateProfile: async (doctorId, profileData) => {
        const response = await api.put(`/doctor/${doctorId}`, profileData)
        return response.data
    },

    getPatientById: async (patientId) => {
        const response = await api.get(`/doctor/patient/${patientId}`)
        return response.data
    },

    createDrugReceipt: async (receiptData) => {
        const response = await api.post('/v1/prescriptions', receiptData)
        return response.data
    },
}

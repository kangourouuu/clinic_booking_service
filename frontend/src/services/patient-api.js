import api from './api'

export const patientService = {
    getProfile: async () => {
        const response = await api.get('/v1/auth/profile')
        return response.data
    },

    updateProfile: async (patientId, profileData) => {
        const config = {}
        if (profileData instanceof FormData) {
            config.headers = { 'Content-Type': undefined }
        }
        const response = await api.put(`/patient/${patientId}`, profileData, config)
        return response.data
    },

    updateProfileData: async (patientId, profileData) => {
        const config = {
            headers: {
                'Content-Type': 'application/json',
                'X-No-Avatar': 'true'
            }
        }
        const response = await api.put(`/patient/${patientId}`, profileData, config)
        return response.data
    },

    getServiceCategories: async () => {
        const response = await api.get('/v1/catalog/categories')
        return response.data
    },

    getCategoryById: async (categoryId) => {
        const response = await api.get(`/v1/catalog/category?service_category_id=${categoryId}`)
        return response.data
    },

    getServiceSubcategories: async (categoryId) => {
        const response = await api.get(`/v1/catalog/subcategories?service_category_id=${categoryId}`)
        return response.data
    },

    getSubcategoryById: async (subcategoryId) => {
        const response = await api.get(`/v1/catalog/subcategory?service_subcategory_id=${subcategoryId}`)
        return response.data
    },

    getServices: async (subcategoryId) => {
        const response = await api.get(`/v1/catalog/services?service_subcategory_id=${subcategoryId}`)
        return response.data
    },

    registerService: async (serviceId, appointmentDate) => {
        const response = await api.post(`/patient/register-service/${serviceId}`, { appointment: appointmentDate })
        return response.data
    },

    getHistoryBooking: async (page = 1, pageSize = 10) => {
        const response = await api.get(`/v1/bookings/history?page=${page}&page_size=${pageSize}`)
        return response.data
    },

    getBookingDetail: async (queueId) => {
        const response = await api.get(`/patient/detail_booking?queueId=${queueId}`)
        return response.data
    },

    reopenBooking: async (bookingId) => {
        const response = await api.post(`/v1/bookings/${bookingId}/reopen`)
        return response.data
    },

    createPaymentCheckout: async (checkoutPayload) => {
        const response = await api.post('/v1/payments/checkout', checkoutPayload)
        return response.data
    },
}

import api from './api'

export const adminService = {
    getPatients: async (page = 1, limit = 10) => {
        const response = await api.get(`/admin/patients?page=${page}&limit=${limit}`)
        return response.data
    },

    createPatient: async (patientData) => {
        const response = await api.post('/admin/create-patient', patientData)
        return response.data
    },

    updatePatient: async (patientId, patientData) => {
        const response = await api.put(`/admin/patient/${patientId}`, patientData)
        return response.data
    },

    deletePatient: async (patientId) => {
        const response = await api.delete(`/admin/patient/${patientId}`)
        return response.data
    },

    createNurse: async (nurseData) => {
        const response = await api.post('/admin/create-nurse', nurseData)
        return response.data
    },

    getAllNurses: async (page = 1, limit = 10) => {
        const response = await api.get(`/admin/nurses?page=${page}&limit=${limit}`)
        return response.data
    },

    getNurseById: async (nurseId) => {
        const response = await api.get(`/admin/nurse/${nurseId}`)
        return response.data
    },

    deleteNurse: async (nurseId) => {
        const response = await api.delete(`/admin/nurse/${nurseId}`)
        return response.data
    },

    createDoctor: async (doctorData) => {
        const response = await api.post('/admin/create-doctor', doctorData)
        return response.data
    },

    getAllDoctors: async (page = 1, limit = 10) => {
        const response = await api.get(`/admin/doctors?page=${page}&limit=${limit}`)
        return response.data
    },

    getDoctorById: async (doctorId) => {
        const response = await api.get(`/admin/doctor/${doctorId}`)
        return response.data
    },

    deleteDoctor: async (doctorId) => {
        const response = await api.delete(`/admin/doctor/${doctorId}`)
        return response.data
    },

    createService: async (serviceData) => {
        const response = await api.post('/v1/catalog/services', serviceData)
        return response.data
    },

    getAllCategories: async () => {
        const response = await api.get('/v1/catalog/categories')
        return response.data
    },

    getAllSubcategories: async (categoryId) => {
        const response = await api.get(`/v1/catalog/subcategories?service_category_id=${categoryId}`)
        return response.data
    },

    getServicesBySubcategory: async (subcategoryId) => {
        const response = await api.get(`/v1/catalog/services?service_subcategory_id=${subcategoryId}`)
        return response.data
    },
}

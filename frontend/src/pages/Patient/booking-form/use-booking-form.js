import { useState, useEffect, useRef } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import toast from 'react-hot-toast'
import api from '../../../services/api'
import { useAuth } from '../../../context/auth-context'
import { DOCTORS } from './booking-options'

const MISSING_SERVICE_MESSAGE = 'Vui lòng chọn dịch vụ từ danh mục trước khi đặt lịch.'

const tomorrowIsoDate = () => {
    const tomorrow = new Date()
    tomorrow.setDate(tomorrow.getDate() + 1)
    return tomorrow.toISOString().split('T')[0]
}

const useBookingForm = () => {
    const { serviceId } = useParams()
    const navigate = useNavigate()
    const { user } = useAuth()
    const hasServiceId = Boolean(serviceId && serviceId !== 'undefined')

    const [service, setService] = useState(null)
    const [serviceLoading, setServiceLoading] = useState(hasServiceId)
    const [serviceError, setServiceError] = useState(hasServiceId ? null : MISSING_SERVICE_MESSAGE)
    const [selectedDoctor, setSelectedDoctor] = useState(DOCTORS[0])
    const [selectedDate, setSelectedDate] = useState(tomorrowIsoDate)
    const [selectedTimeSlot, setSelectedTimeSlot] = useState('09:00')
    const [notes, setNotes] = useState('')
    const [loading, setLoading] = useState(false)
    const submittingRef = useRef(false)

    useEffect(() => {
        const handlePageShow = (event) => {
            if (event.persisted) {
                submittingRef.current = false
                setLoading(false)
            }
        }
        window.addEventListener('pageshow', handlePageShow)
        return () => window.removeEventListener('pageshow', handlePageShow)
    }, [])

    useEffect(() => {
        if (!hasServiceId) {
            setService(null)
            setServiceLoading(false)
            setServiceError(MISSING_SERVICE_MESSAGE)
            return undefined
        }

        let cancelled = false
        setServiceLoading(true)
        setServiceError(null)
        api.get(`/v1/catalog/services/${serviceId}`)
            .then((res) => {
                if (cancelled) return
                const data = res.data?.data
                if (data) {
                    setService(data)
                } else {
                    const message = 'Không tìm thấy thông tin dịch vụ.'
                    setServiceError(message)
                    toast.error(message)
                }
            })
            .catch((err) => {
                if (cancelled) return
                const message = err.response?.data?.error || 'Không thể tải thông tin dịch vụ.'
                setServiceError(message)
                toast.error(message)
            })
            .finally(() => {
                if (!cancelled) setServiceLoading(false)
            })

        return () => {
            cancelled = true
        }
    }, [serviceId, hasServiceId])

    const submit = async () => {
        if (submittingRef.current) return
        if (!service) {
            toast.error(serviceError || 'Vui lòng chọn dịch vụ khám!')
            return
        }
        if (!selectedDoctor || !selectedDate || !selectedTimeSlot) {
            toast.error('Vui lòng chọn đầy đủ bác sĩ, ngày khám và khung giờ!')
            return
        }

        submittingRef.current = true
        setLoading(true)
        let redirected = false

        try {
            const appointmentDate = `${selectedDate}T${selectedTimeSlot}:00+07:00`
            const bookingPayload = {
                patient_id: user?.id || user?.patient_id || '',
                patient_name: user?.name || user?.full_name || 'Bệnh nhân',
                patient_email: user?.email || '',
                patient_phone: user?.phone || user?.phone_number || '',
                service_id: String(service.service_id),
                service_name: service.service_name,
                service_code: service.service_code,
                service_cost: service.cost,
                doctor_id: selectedDoctor.id,
                doctor_name: selectedDoctor.name,
                appointment_date: appointmentDate,
                time_slot: selectedTimeSlot,
                notes,
            }

            const bookingRes = await api.post('/v1/bookings', bookingPayload)

            const checkoutPayload = {
                booking_queue_id: bookingRes.data?.data?.queue_id,
                patient_name: bookingPayload.patient_name,
                patient_email: bookingPayload.patient_email,
                patient_phone: bookingPayload.patient_phone,
                service_id: bookingPayload.service_id,
                appointment_date: appointmentDate,
            }

            const paymentRes = await api.post('/v1/payments/checkout', checkoutPayload)
            if (paymentRes.data?.data?.checkout_url) {
                toast.success('Đặt chỗ thành công! Đang chuyển hướng đến cổng thanh toán bảo mật...')
                redirected = true
                window.location.href = paymentRes.data.data.checkout_url
            } else {
                toast.success('Đặt chỗ thành công!')
                navigate('/patient/bookings')
            }
        } catch (error) {
            console.error('Booking error:', error)
            toast.error(error.response?.data?.error || error.message || 'Không thể tạo lịch hẹn')
        } finally {
            if (!redirected) {
                submittingRef.current = false
                setLoading(false)
            }
        }
    }

    return {
        user,
        navigate,
        service,
        serviceLoading,
        serviceError,
        selectedDoctor,
        setSelectedDoctor,
        selectedDate,
        setSelectedDate,
        selectedTimeSlot,
        setSelectedTimeSlot,
        notes,
        setNotes,
        loading,
        submit,
    }
}

export default useBookingForm

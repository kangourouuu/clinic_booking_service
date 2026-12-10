const BOOKING_STATUS_META = {
    'pending payment': {
        label: 'Pending payment',
        badgeClass: 'bg-warning-100 text-warning-800',
    },
    expired: {
        label: 'Expired',
        badgeClass: 'bg-error-100 text-error-800',
    },
    waiting: {
        label: 'Waiting',
        badgeClass: 'bg-primary-100 text-primary-800',
    },
    'in progress': {
        label: 'In progress',
        badgeClass: 'bg-primary-100 text-primary-800',
    },
    completed: {
        label: 'Completed',
        badgeClass: 'bg-success-100 text-success-800',
    },
    cancelled: {
        label: 'Cancelled',
        badgeClass: 'bg-slate-200 text-slate-700',
    },
    'created drug receipt': {
        label: 'Prescription ready',
        badgeClass: 'bg-teal-100 text-teal-800',
    },
}

export const CONFLICT_MESSAGE = 'This slot or booking is no longer available. Please book a new appointment.'
export const PAYMENT_WINDOW_CLOSED_MESSAGE = 'Your payment window has closed. Please try again.'

export const getBookingStatusMeta = (status) => {
    if (!status) {
        return { label: 'Unknown', badgeClass: 'bg-gray-100 text-gray-700' }
    }
    return BOOKING_STATUS_META[status] || { label: status, badgeClass: 'bg-gray-100 text-gray-700' }
}

export const canContinuePayment = (booking) => {
    if (!booking || booking.booking_status !== 'expired') {
        return false
    }
    const queueId = Number(booking.queue_id)
    return Number.isInteger(queueId) && queueId > 0
}

export const normalizeBookingHistoryResponse = (response) => {
    if (Array.isArray(response)) {
        return { items: response, total: response.length }
    }
    const payload = response?.data
    if (Array.isArray(payload)) {
        const rawTotal = response?.pagination?.total
        const total = typeof rawTotal === 'number' && rawTotal >= payload.length ? rawTotal : payload.length
        return { items: payload, total }
    }
    if (payload && typeof payload === 'object') {
        if (Array.isArray(payload.Data)) {
            const rawTotal = payload.Pagination?.total
            const total = typeof rawTotal === 'number' && rawTotal >= payload.Data.length ? rawTotal : payload.Data.length
            return { items: payload.Data, total }
        }
        if (Array.isArray(payload.data)) {
            const rawTotal = payload.pagination?.total
            const total = typeof rawTotal === 'number' && rawTotal >= payload.data.length ? rawTotal : payload.data.length
            return { items: payload.data, total }
        }
    }
    return { items: [], total: 0 }
}

const unwrapPayload = (res) => {
    if (!res || typeof res !== 'object') {
        return {}
    }
    if (res.data && typeof res.data === 'object' && !Array.isArray(res.data)) {
        if (res.data.data && typeof res.data.data === 'object' && !Array.isArray(res.data.data)) {
            return res.data.data
        }
        return res.data
    }
    return res
}

export const buildReopenCheckoutPayload = (booking, reopened = {}, user = null) => {
    const source = reopened && typeof reopened === 'object' ? reopened : {}
    const queueId = Number(source.queue_id ?? booking?.queue_id)
    const serviceId = source.service_id || booking?.service_id || ''
    const patientName = source.patient_name || booking?.patient_name || user?.name || user?.full_name || ''
    const patientEmail = source.patient_email || booking?.patient_email || user?.email || ''
    const patientPhone =
        source.patient_phone_number ||
        source.patient_phone ||
        booking?.patient_phone_number ||
        booking?.patient_phone ||
        user?.phone ||
        user?.phone_number ||
        ''
    const appointmentDate =
        source.appointment_date ||
        source.appointment ||
        booking?.appointment_date ||
        booking?.appointment ||
        ''

    return {
        booking_queue_id: queueId,
        service_id: serviceId ? String(serviceId) : '',
        patient_name: patientName,
        patient_email: patientEmail,
        patient_phone: patientPhone,
        appointment_date: appointmentDate,
    }
}

export const isConflictError = (error) => error?.response?.status === 409 || error?.status === 409

export const getContinuePaymentErrorMessage = (error, { reopened = false } = {}) => {
    const status = error?.response?.status || error?.status
    if (status === 409) {
        return reopened ? PAYMENT_WINDOW_CLOSED_MESSAGE : CONFLICT_MESSAGE
    }
    if (status === 403) {
        return error?.response?.data?.error || 'You do not have permission to continue payment for this booking.'
    }
    if (status === 404) {
        return error?.response?.data?.error || 'Booking not found.'
    }
    return error?.response?.data?.error || error?.message || 'Unable to continue payment. Please try again.'
}

const createFlowError = (error, reopened) => {
    const wrapped = new Error(getContinuePaymentErrorMessage(error, { reopened }))
    wrapped.status = error?.response?.status || error?.status || null
    wrapped.reopened = reopened
    wrapped.cause = error
    return wrapped
}

export const continueExpiredBookingPayment = async ({
    booking,
    user,
    reopenBooking,
    createCheckout,
    redirect,
}) => {
    if (!canContinuePayment(booking)) {
        const err = new Error('Only expired bookings with a valid ID can continue payment.')
        err.status = 409
        err.reopened = false
        throw err
    }

    let reopenResponse
    try {
        reopenResponse = await reopenBooking(booking.queue_id)
    } catch (error) {
        throw createFlowError(error, false)
    }

    const reopenedBooking = unwrapPayload(reopenResponse)
    const checkoutPayload = buildReopenCheckoutPayload(booking, reopenedBooking, user)

    let checkoutResponse
    try {
        checkoutResponse = await createCheckout(checkoutPayload)
    } catch (error) {
        throw createFlowError(error, true)
    }

    const checkoutData = unwrapPayload(checkoutResponse)
    const checkoutUrl = checkoutData?.checkout_url || checkoutResponse?.checkout_url || ''
    if (!checkoutUrl) {
        const err = new Error('Checkout URL was not returned. Please try again.')
        err.status = null
        err.reopened = true
        throw err
    }

    redirect(checkoutUrl)
    return checkoutUrl
}

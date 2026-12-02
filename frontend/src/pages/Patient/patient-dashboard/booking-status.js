import { CheckCircle, Clock, XCircle, AlertCircle, Loader, Pill } from 'lucide-react'

const statusMap = {
    waiting: { text: 'Chờ đến khám', tone: 'bg-warning-100 text-warning-800', Icon: Loader, spin: true },
    confirmed: { text: 'Đã xác nhận', tone: 'bg-primary-100 text-primary-800', Icon: CheckCircle },
    completed: { text: 'Đã khám', tone: 'bg-success-100 text-success-800', Icon: CheckCircle },
    'created drug receipt': { text: 'Đã lập đơn thuốc', tone: 'bg-teal-100 text-teal-800', Icon: Pill },
    'pending payment': { text: 'Chờ thanh toán', tone: 'bg-warning-100 text-warning-800', Icon: Clock },
    expired: { text: 'Hết hạn thanh toán', tone: 'bg-error-100 text-error-800', Icon: XCircle },
    'in progress': { text: 'Đang khám', tone: 'bg-primary-100 text-primary-800', Icon: Loader },
    cancelled: { text: 'Đã hủy', tone: 'bg-error-100 text-error-800', Icon: XCircle },
}

const unknownStatus = { text: 'Không xác định', tone: 'bg-gray-100 text-gray-800', Icon: AlertCircle }

export const getBookingStatus = (status) => statusMap[status] || unknownStatus

export const formatBookingDay = (dateString) => {
    if (!dateString) return 'N/A'
    return new Date(dateString).toLocaleDateString('vi-VN', { day: '2-digit', month: '2-digit', year: 'numeric' })
}

export const shortQueueId = (queueId) => (queueId ? String(queueId).substring(0, 8) : '')

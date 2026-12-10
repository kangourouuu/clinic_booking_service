import { formatBookingDay, getBookingStatus, shortQueueId } from './booking-status'
import StatusIcon from './status-icon'

const Row = ({ label, children }) => (
    <div className="flex justify-between gap-4">
        <span>{label}:</span>
        <strong className="text-right">{children}</strong>
    </div>
)

const BookingDetailCard = ({ booking }) => {
    const status = getBookingStatus(booking.booking_status)
    const hasPrescription = booking.drug_name || booking.notes || booking.usage_instructions
    return (
        <section className="card space-y-4 lg:sticky lg:top-24">
            <h2 className="text-2xl font-bold">Chi tiết lịch hẹn</h2>
            <div className="rounded-lg border border-line bg-gray-50 p-4">
                <h3 className="mb-2 text-lg font-bold">{booking.service_name}</h3>
                <span className={`inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-sm font-semibold ${status.tone}`}>
                    <StatusIcon status={booking.booking_status} className="h-4 w-4" />
                    {status.text}
                </span>
            </div>
            <div className="space-y-3 border-t border-line pt-4 text-sm text-gray-700">
                <Row label="Mã lịch hẹn">#{shortQueueId(booking.queue_id)}</Row>
                <Row label="Ngày hẹn">{formatBookingDay(booking.appointment)}</Row>
                <Row label="Giờ hẹn">{booking.time_slot || 'Chưa xác định'}</Row>
                {booking.doctor_name && <Row label="Bác sĩ">{booking.doctor_name}</Row>}
            </div>
            <div className="border-t border-line pt-4">
                <h3 className="mb-2 text-lg font-bold">Đơn thuốc</h3>
                {hasPrescription ? (
                    <div className="space-y-3 text-sm text-gray-700">
                        {booking.drug_name && <Row label="Tên thuốc">{booking.drug_name}</Row>}
                        {booking.usage_instructions && <Row label="Hướng dẫn">{booking.usage_instructions}</Row>}
                        {booking.notes && <Row label="Ghi chú">{booking.notes}</Row>}
                    </div>
                ) : (
                    <p className="text-sm text-ink-muted">Chưa có đơn thuốc được tạo</p>
                )}
            </div>
        </section>
    )
}

export default BookingDetailCard

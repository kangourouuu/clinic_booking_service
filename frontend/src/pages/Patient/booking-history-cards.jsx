import { canContinuePayment, getBookingStatusMeta } from '../../utils/continue-payment'
import ContinuePaymentButton from './continue-payment-button'
import { formatBookingDate, formatCost } from './booking-history-format'

const Field = ({ label, children }) => (
    <div>
        <dt className="text-xs font-medium uppercase tracking-wide text-ink-muted">{label}</dt>
        <dd className="mt-0.5 text-sm text-ink">{children}</dd>
    </div>
)

const BookingHistoryCards = ({ bookings, reopeningId, onContinuePayment }) => (
    <ul className="space-y-3 md:hidden">
        {bookings.map((booking, index) => {
            const statusMeta = getBookingStatusMeta(booking.booking_status)
            return (
                <li key={booking.queue_id ?? index} className="card space-y-3">
                    <div className="flex items-start justify-between gap-3">
                        <div className="min-w-0">
                            <p className="font-semibold text-ink">{booking.service_name}</p>
                            <p className="text-sm text-ink-muted">{booking.service_code}</p>
                        </div>
                        <span className={`inline-flex shrink-0 items-center rounded-full px-2.5 py-0.5 text-xs font-medium ${statusMeta.badgeClass}`}>
                            {statusMeta.label}
                        </span>
                    </div>
                    <dl className="grid grid-cols-2 gap-3">
                        <Field label="Ngày hẹn">{formatBookingDate(booking.appointment)}</Field>
                        <Field label="Chi phí"><span className="font-semibold text-success-700">{formatCost(booking.cost)}</span></Field>
                        <Field label="Ngày tạo">{formatBookingDate(booking.created_at)}</Field>
                        <Field label="Tên bệnh nhân">{booking.patient_name}</Field>
                        <Field label="Email"><span className="break-all">{booking.patient_email}</span></Field>
                        <Field label="Số điện thoại">{booking.patient_phone_number}</Field>
                    </dl>
                    {canContinuePayment(booking) && (
                        <ContinuePaymentButton
                            booking={booking}
                            reopeningId={reopeningId}
                            onContinuePayment={onContinuePayment}
                            className="w-full"
                        />
                    )}
                </li>
            )
        })}
    </ul>
)

export default BookingHistoryCards

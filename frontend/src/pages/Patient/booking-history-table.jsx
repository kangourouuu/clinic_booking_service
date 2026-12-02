import { canContinuePayment, getBookingStatusMeta } from '../../utils/continue-payment'
import BookingHistoryCards from './booking-history-cards'
import ContinuePaymentButton from './continue-payment-button'
import { formatBookingDate, formatCost } from './booking-history-format'

const columns = [
    'Tên bệnh nhân',
    'Email',
    'Số điện thoại',
    'Dịch vụ',
    'Mã DV',
    'Chi phí',
    'Trạng thái',
    'Ngày hẹn',
    'Ngày tạo',
    'Thao tác',
]

const cell = 'whitespace-nowrap px-3 py-3 text-sm text-gray-700'

const BookingHistoryTable = ({ bookings, reopeningId, onContinuePayment }) => (
    <>
        <BookingHistoryCards bookings={bookings} reopeningId={reopeningId} onContinuePayment={onContinuePayment} />
        <div className="hidden overflow-hidden rounded-lg border border-line bg-surface shadow-elevation-1 md:block">
            <div className="overflow-x-auto">
                <table className="min-w-full divide-y divide-line">
                    <thead className="bg-gray-100">
                        <tr>
                            {columns.map((column) => (
                                <th key={column} scope="col" className="whitespace-nowrap px-3 py-3 text-left text-sm font-semibold text-ink">
                                    {column}
                                </th>
                            ))}
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-line">
                        {bookings.map((booking, index) => {
                            const statusMeta = getBookingStatusMeta(booking.booking_status)
                            return (
                                <tr key={booking.queue_id ?? index} className="hover:bg-gray-50">
                                    <td className={`${cell} font-medium text-ink`}>{booking.patient_name}</td>
                                    <td className={cell}>{booking.patient_email}</td>
                                    <td className={cell}>{booking.patient_phone_number}</td>
                                    <td className={cell}>{booking.service_name}</td>
                                    <td className={cell}>
                                        <span className="inline-flex items-center rounded-full bg-primary-100 px-2.5 py-0.5 text-xs font-medium text-primary-800">
                                            {booking.service_code}
                                        </span>
                                    </td>
                                    <td className={`${cell} font-semibold text-success-700`}>{formatCost(booking.cost)}</td>
                                    <td className={cell}>
                                        <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ${statusMeta.badgeClass}`}>
                                            {statusMeta.label}
                                        </span>
                                    </td>
                                    <td className={`${cell} text-primary-700`}>{formatBookingDate(booking.appointment)}</td>
                                    <td className={cell}>{formatBookingDate(booking.created_at)}</td>
                                    <td className={cell}>
                                        {canContinuePayment(booking) && (
                                            <ContinuePaymentButton
                                                booking={booking}
                                                reopeningId={reopeningId}
                                                onContinuePayment={onContinuePayment}
                                            />
                                        )}
                                    </td>
                                </tr>
                            )
                        })}
                    </tbody>
                </table>
            </div>
        </div>
    </>
)

export default BookingHistoryTable

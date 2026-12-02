import { Calendar, FileText, User, Mail, Phone, DollarSign, Tag, CreditCard, Activity } from 'lucide-react'
import Button from '../../components/ui/Button'
import { canContinuePayment, getBookingStatusMeta } from '../../utils/continue-payment'

const formatDate = (dateString) => {
    if (!dateString) return 'N/A'
    const date = new Date(dateString)
    if (Number.isNaN(date.getTime())) return 'Ngày không hợp lệ'
    return date.toLocaleString('vi-VN', {
        day: '2-digit',
        month: '2-digit',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
    })
}

const headerCell = 'px-3 py-3.5 text-left text-sm font-semibold text-gray-900'
const bodyCell = 'whitespace-nowrap px-3 py-4 text-sm text-gray-500'

const BookingHistoryTable = ({ bookings, reopeningId, onContinuePayment }) => (
    <div className="shadow-2xl rounded-xl overflow-hidden bg-white border border-gray-200">
        <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-gray-200">
                <thead className="bg-gray-50">
                    <tr>
                        <th scope="col" className="py-3.5 pl-4 pr-3 text-left text-sm font-semibold text-gray-900 sm:pl-6"><User className="inline h-5 w-5 mr-1 text-primary-600" />Tên bệnh nhân</th>
                        <th scope="col" className={headerCell}><Mail className="inline h-5 w-5 mr-1 text-primary-600" />Email</th>
                        <th scope="col" className={headerCell}><Phone className="inline h-5 w-5 mr-1 text-primary-600" />Số điện thoại</th>
                        <th scope="col" className={headerCell}><FileText className="inline h-5 w-5 mr-1 text-primary-600" />Dịch vụ</th>
                        <th scope="col" className={headerCell}><Tag className="inline h-5 w-5 mr-1 text-primary-600" />Mã DV</th>
                        <th scope="col" className={headerCell}><DollarSign className="inline h-5 w-5 mr-1 text-green-600" />Chi phí</th>
                        <th scope="col" className={headerCell}><Activity className="inline h-5 w-5 mr-1 text-primary-600" />Trạng thái</th>
                        <th scope="col" className={headerCell}><Calendar className="inline h-5 w-5 mr-1 text-primary-600" />Ngày hẹn</th>
                        <th scope="col" className={headerCell}><Calendar className="inline h-5 w-5 mr-1 text-gray-500" />Ngày tạo</th>
                        <th scope="col" className={headerCell}>Thao tác</th>
                    </tr>
                </thead>
                <tbody className="divide-y divide-gray-200 bg-white">
                    {bookings.map((booking, idx) => {
                        const statusMeta = getBookingStatusMeta(booking.booking_status)
                        return (
                            <tr key={booking.queue_id ?? idx} className="hover:bg-gray-50 transition-colors duration-200">
                                <td className="whitespace-nowrap py-4 pl-4 pr-3 text-sm font-medium text-gray-900 sm:pl-6">{booking.patient_name}</td>
                                <td className={bodyCell}>{booking.patient_email}</td>
                                <td className={bodyCell}>{booking.patient_phone_number}</td>
                                <td className={bodyCell}>{booking.service_name}</td>
                                <td className={bodyCell}>
                                    <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-primary-100 text-primary-800">
                                        {booking.service_code}
                                    </span>
                                </td>
                                <td className="whitespace-nowrap px-3 py-4 text-sm text-green-600 font-semibold">{booking.cost?.toLocaleString('vi-VN', { style: 'currency', currency: 'VND' })}</td>
                                <td className={bodyCell}>
                                    <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ${statusMeta.badgeClass}`}>
                                        {statusMeta.label}
                                    </span>
                                </td>
                                <td className="whitespace-nowrap px-3 py-4 text-sm text-primary-600">{formatDate(booking.appointment)}</td>
                                <td className={bodyCell}>{formatDate(booking.created_at)}</td>
                                <td className={bodyCell}>
                                    {canContinuePayment(booking) && (
                                        <Button
                                            type="button"
                                            size="sm"
                                            loading={reopeningId === booking.queue_id}
                                            disabled={reopeningId !== null}
                                            onClick={() => onContinuePayment(booking)}
                                        >
                                            <CreditCard className="mr-1.5 h-4 w-4" />
                                            Continue payment
                                        </Button>
                                    )}
                                </td>
                            </tr>
                        )
                    })}
                </tbody>
            </table>
        </div>
    </div>
)

export default BookingHistoryTable

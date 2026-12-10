import { formatBookingDay, getBookingStatus, shortQueueId } from './booking-status'
import StatusIcon from './status-icon'

const BookingCard = ({ booking, onClick, isSelected }) => {
    const status = getBookingStatus(booking.booking_status)
    return (
        <button
            type="button"
            onClick={onClick}
            aria-pressed={isSelected}
            className={`flex w-full items-center gap-3 rounded-lg border-2 p-4 text-left transition-colors duration-base ${
                isSelected ? 'border-brand bg-primary-50' : 'border-line bg-surface hover:border-primary-300 hover:bg-gray-50'
            }`}
        >
            <span className={`flex h-12 w-12 shrink-0 items-center justify-center rounded-full ${status.tone}`}>
                <StatusIcon status={booking.booking_status} className="h-6 w-6" />
            </span>
            <span className="min-w-0 flex-1">
                <span className="block truncate font-semibold text-ink">{booking.service_name}</span>
                <span className="block text-sm text-ink-muted">#{shortQueueId(booking.queue_id)}</span>
            </span>
            <span className="shrink-0 text-right">
                <span className="block text-sm font-bold text-ink">{formatBookingDay(booking.appointment)}</span>
                <span className="block text-xs font-semibold text-ink-muted">{status.text}</span>
            </span>
        </button>
    )
}

export default BookingCard

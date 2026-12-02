import { CreditCard } from 'lucide-react'
import Button from '../../components/ui/Button'

const ContinuePaymentButton = ({ booking, reopeningId, onContinuePayment, className }) => (
    <Button
        type="button"
        size="sm"
        loading={reopeningId === booking.queue_id}
        disabled={reopeningId !== null}
        onClick={() => onContinuePayment(booking)}
        className={className}
    >
        <CreditCard className="mr-1.5 h-4 w-4" aria-hidden="true" />
        Continue payment
    </Button>
)

export default ContinuePaymentButton

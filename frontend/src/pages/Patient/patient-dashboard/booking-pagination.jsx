import { ArrowLeft, ArrowRight } from 'lucide-react'
import Button from '../../../components/ui/Button'

const BookingPagination = ({ currentPage, totalPages, onPageChange }) => (
    <nav aria-label="Phân trang" className="mt-6 flex items-center justify-center gap-2">
        <Button variant="secondary" aria-label="Trang trước" onClick={() => onPageChange(currentPage - 1)} disabled={currentPage === 1}>
            <ArrowLeft className="h-4 w-4" aria-hidden="true" />
        </Button>
        <span className="rounded-md border border-line bg-gray-100 px-3 py-2 font-medium text-gray-700">
            Trang {currentPage} / {totalPages}
        </span>
        <Button variant="secondary" aria-label="Trang sau" onClick={() => onPageChange(currentPage + 1)} disabled={currentPage === totalPages}>
            <ArrowRight className="h-4 w-4" aria-hidden="true" />
        </Button>
    </nav>
)

export default BookingPagination

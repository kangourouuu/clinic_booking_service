import { useCallback, useEffect, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import Layout from '../../components/layout/Layout'
import { Calendar, Info, ChevronLeft, ChevronRight, AlertTriangle } from 'lucide-react'
import { patientService } from '../../services/apiServices'
import { useAuth } from '../../context/auth-context'
import toast from 'react-hot-toast'
import Button from '../../components/ui/Button'
import Loading from '../../components/ui/Loading'
import BookingHistoryTable from './booking-history-table'
import {
    normalizeBookingHistoryResponse,
} from '../../utils/continue-payment'
import { createContinuePaymentRunner } from '../../utils/continue-payment-runner'

const BookingHistory = () => {
    const [bookings, setBookings] = useState([])
    const [loading, setLoading] = useState(true)
    const [error, setError] = useState(null)
    const [actionError, setActionError] = useState(null)
    const [reopeningId, setReopeningId] = useState(null)
    const continueRunnerRef = useRef(null)
    const { user } = useAuth()
    const [currentPage, setCurrentPage] = useState(1)
    const [totalPages, setTotalPages] = useState(1)
    const [totalItems, setTotalItems] = useState(0)
    const pageSize = 10

    const fetchBookings = useCallback(async ({ silent = false } = {}) => {
        if (!user) {
            setLoading(false)
            setError('Bạn cần đăng nhập để xem lịch sử đặt lịch.')
            return
        }

        try {
            if (!silent) {
                setLoading(true)
            }
            const response = await patientService.getHistoryBooking(currentPage, pageSize)
            const { items, total } = normalizeBookingHistoryResponse(response)
            setBookings(items)
            setTotalItems(total)
            setTotalPages(Math.max(1, Math.ceil(total / pageSize)))
        } catch (err) {
            if (!silent) {
                setError(err.message || 'Không thể tải lịch sử đặt lịch. Vui lòng thử lại sau.')
                toast.error('Đã xảy ra lỗi khi tải dữ liệu.')
            }
        } finally {
            if (!silent) {
                setLoading(false)
            }
        }
    }, [user, currentPage])

    useEffect(() => {
        fetchBookings()
    }, [fetchBookings])

    useEffect(() => {
        const handlePageShow = (event) => {
            if (event.persisted) {
                continueRunnerRef.current?.reset()
                setReopeningId(null)
                fetchBookings({ silent: true })
            }
        }
        window.addEventListener('pageshow', handlePageShow)
        return () => window.removeEventListener('pageshow', handlePageShow)
    }, [fetchBookings])

    const handleContinuePayment = async (booking) => {
        if (!continueRunnerRef.current) {
            continueRunnerRef.current = createContinuePaymentRunner()
        }
        setActionError(null)
        await continueRunnerRef.current.run({
            booking,
            user,
            reopenBooking: (id) => patientService.reopenBooking(id),
            createCheckout: (payload) => patientService.createPaymentCheckout(payload),
            redirect: (url) => {
                window.location.href = url
            },
            refreshBookings: () => fetchBookings({ silent: true }),
            onStart: (queueId) => setReopeningId(queueId),
            onError: ({ message, showBookAgain }) => {
                setActionError({
                    message,
                    showBookAgain,
                })
                toast.error(message)
            },
            onSettled: () => setReopeningId(null),
        })
    }

    const handlePrevPage = () => {
        setCurrentPage(prev => Math.max(prev - 1, 1))
    }

    const handleNextPage = () => {
        setCurrentPage(prev => Math.min(prev + 1, totalPages))
    }

    return (
        <Layout>
            <div className="bg-medical-hero py-8">
                <div className="page-container">
                    <div className="mb-8 text-center">
                        <h1 className="mb-2 text-3xl font-extrabold md:text-4xl">Lịch sử Đặt lịch</h1>
                        <p className="text-lg text-ink-muted">Xem lại toàn bộ các lần đặt lịch khám của bạn.</p>
                    </div>

                    {actionError && (
                        <div role="alert" className="mb-6 flex flex-col gap-3 rounded-lg border border-error-200 bg-error-50 p-4 sm:flex-row sm:items-center sm:justify-between">
                            <div className="flex items-start gap-3 text-error-800">
                                <AlertTriangle className="mt-0.5 h-5 w-5 shrink-0 text-error-600" aria-hidden="true" />
                                <p className="text-sm font-medium">{actionError.message}</p>
                            </div>
                            {actionError.showBookAgain && (
                                <Link to="/patient/service-registration" className="btn-danger shrink-0">
                                    Book again
                                </Link>
                            )}
                        </div>
                    )}

                    {loading ? (
                        <div className="flex items-center justify-center py-12"><Loading size="lg" text="Đang tải..." /></div>
                    ) : error ? (
                        <div role="alert" className="rounded-lg border border-error-200 bg-error-50 px-6 py-12 text-center">
                            <Info className="mx-auto mb-4 h-12 w-12 text-error-600" aria-hidden="true" />
                            <p className="text-xl font-semibold text-error-800">{error}</p>
                        </div>
                    ) : bookings.length === 0 ? (
                        <div className="card py-12 text-center">
                            <Calendar className="mx-auto mb-4 h-16 w-16 text-gray-400" aria-hidden="true" />
                            <p className="text-xl font-semibold">Không có lịch sử đặt lịch</p>
                            <p className="mt-2 text-ink-muted">Bạn chưa thực hiện đặt lịch khám nào.</p>
                        </div>
                    ) : (
                        <>
                            <BookingHistoryTable
                                bookings={bookings}
                                reopeningId={reopeningId}
                                onContinuePayment={handleContinuePayment}
                            />
                            <div className="mt-6 flex flex-col items-center justify-between gap-3 sm:flex-row">
                                <p className="text-sm text-gray-700">
                                    Hiển thị <span className="font-medium">{(currentPage - 1) * pageSize + 1}</span> - <span className="font-medium">{Math.min(currentPage * pageSize, totalItems)}</span> trên <span className="font-medium">{totalItems}</span> kết quả
                                </p>
                                <div className="flex gap-2">
                                    <Button onClick={handlePrevPage} disabled={currentPage === 1} variant="secondary">
                                        <ChevronLeft className="mr-1 h-5 w-5" aria-hidden="true" />
                                        Trước
                                    </Button>
                                    <Button onClick={handleNextPage} disabled={currentPage >= totalPages} variant="secondary">
                                        Sau
                                        <ChevronRight className="ml-1 h-5 w-5" aria-hidden="true" />
                                    </Button>
                                </div>
                            </div>
                        </>
                    )}
                </div>
            </div>
        </Layout>
    )
}

export default BookingHistory

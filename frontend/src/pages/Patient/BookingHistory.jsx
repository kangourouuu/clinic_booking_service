import { useCallback, useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import Layout from '../../components/layout/Layout';
import { Calendar, Info, ChevronLeft, ChevronRight, AlertTriangle } from 'lucide-react';
import { patientService } from '../../services/apiServices';
import { useAuth } from '../../context/auth-context';
import toast from 'react-hot-toast';
import Button from '../../components/ui/Button';
import BookingHistoryTable from './booking-history-table';
import { normalizeBookingHistoryResponse } from '../../utils/continue-payment';
import { createContinuePaymentRunner } from '../../utils/continue-payment-runner';

const BookingHistory = () => {
    const [bookings, setBookings] = useState([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState(null);
    const [actionError, setActionError] = useState(null);
    const [reopeningId, setReopeningId] = useState(null);
    const continueRunnerRef = useRef(null);
    const { user } = useAuth();
    const [currentPage, setCurrentPage] = useState(1);
    const [totalPages, setTotalPages] = useState(1);
    const [totalItems, setTotalItems] = useState(0);
    const pageSize = 10;

    const fetchBookings = useCallback(async ({ silent = false } = {}) => {
        if (!user) {
            setLoading(false);
            setError("Bạn cần đăng nhập để xem lịch sử đặt lịch.");
            return;
        }

        try {
            if (!silent) {
                setLoading(true);
            }
            const response = await patientService.getHistoryBooking(currentPage, pageSize);
            const { items, total } = normalizeBookingHistoryResponse(response);
            setBookings(items);
            setTotalItems(total);
            setTotalPages(Math.max(1, Math.ceil(total / pageSize)));
        } catch (err) {
            if (!silent) {
                console.error("Error fetching booking history:", err);
                setError(err.message || 'Không thể tải lịch sử đặt lịch. Vui lòng thử lại sau.');
                toast.error('Đã xảy ra lỗi khi tải dữ liệu.');
            }
        } finally {
            if (!silent) {
                setLoading(false);
            }
        }
    }, [user, currentPage]);

    useEffect(() => {
        fetchBookings();
    }, [fetchBookings]);

    useEffect(() => {
        const handlePageShow = (event) => {
            if (event.persisted) {
                continueRunnerRef.current?.reset();
                setReopeningId(null);
                fetchBookings({ silent: true });
            }
        };
        window.addEventListener('pageshow', handlePageShow);
        return () => window.removeEventListener('pageshow', handlePageShow);
    }, [fetchBookings]);

    const handleContinuePayment = async (booking) => {
        if (!continueRunnerRef.current) {
            continueRunnerRef.current = createContinuePaymentRunner();
        }
        setActionError(null);
        await continueRunnerRef.current.run({
            booking,
            user,
            reopenBooking: (id) => patientService.reopenBooking(id),
            createCheckout: (payload) => patientService.createPaymentCheckout(payload),
            redirect: (url) => {
                window.location.href = url;
            },
            refreshBookings: () => fetchBookings({ silent: true }),
            onStart: (queueId) => setReopeningId(queueId),
            onError: ({ message, showBookAgain }) => {
                setActionError({ message, showBookAgain });
                toast.error(message);
            },
            onSettled: () => setReopeningId(null),
        });
    };

    const handlePrevPage = () => {
        setCurrentPage(prev => Math.max(prev - 1, 1));
    };

    const handleNextPage = () => {
        setCurrentPage(prev => Math.min(prev + 1, totalPages));
    };

    return (
        <Layout>
            <div className="min-h-screen bg-gradient-to-br from-primary-50 via-white to-primary-100 py-8">
                <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
                    <div className="text-center mb-12">
                        <h1 className="text-4xl font-extrabold text-gray-900 mb-2">Lịch sử Đặt lịch</h1>
                        <p className="text-lg text-gray-600">Xem lại toàn bộ các lần đặt lịch khám của bạn.</p>
                    </div>

                    {actionError && (
                        <div role="alert" className="mb-6 flex flex-col gap-3 rounded-lg border border-red-200 bg-red-50 p-4 sm:flex-row sm:items-center sm:justify-between">
                            <div className="flex items-start gap-3 text-red-800">
                                <AlertTriangle className="mt-0.5 h-5 w-5 shrink-0 text-red-600" />
                                <p className="text-sm font-medium">{actionError.message}</p>
                            </div>
                            {actionError.showBookAgain && (
                                <Link
                                    to="/patient/service-registration"
                                    className="inline-flex shrink-0 items-center justify-center rounded-lg bg-red-600 px-4 py-2 text-sm font-medium text-white hover:bg-red-700"
                                >
                                    Book again
                                </Link>
                            )}
                        </div>
                    )}

                    {loading ? (
                        <div className="flex justify-center items-center py-12">
                            <div className="animate-spin rounded-full h-16 w-16 border-b-2 border-blue-600"></div>
                        </div>
                    ) : error ? (
                        <div className="text-center py-12 px-6 bg-red-50 rounded-lg shadow-md">
                            <Info className="h-12 w-12 text-red-500 mx-auto mb-4" />
                            <p className="text-xl font-semibold text-red-700">{error}</p>
                        </div>
                    ) : bookings.length === 0 ? (
                        <div className="text-center py-12 px-6 bg-white rounded-xl shadow-lg border border-gray-200">
                            <Calendar className="h-16 w-16 text-gray-300 mx-auto mb-4" />
                            <p className="text-xl font-semibold text-gray-800">Không có lịch sử đặt lịch</p>
                            <p className="text-gray-600 mt-2">Bạn chưa thực hiện đặt lịch khám nào.</p>
                        </div>
                    ) : (
                        <>
                            <BookingHistoryTable
                                bookings={bookings}
                                reopeningId={reopeningId}
                                onContinuePayment={handleContinuePayment}
                            />
                            <div className="flex items-center justify-between mt-6">
                                <div>
                                    <p className="text-sm text-gray-700">
                                        Hiển thị <span className="font-medium">{(currentPage - 1) * pageSize + 1}</span> - <span className="font-medium">{Math.min(currentPage * pageSize, totalItems)}</span> trên <span className="font-medium">{totalItems}</span> kết quả
                                    </p>
                                </div>
                                <div className="flex gap-2">
                                    <Button onClick={handlePrevPage} disabled={currentPage === 1} variant="outline" className="border-gray-300 hover:bg-gray-100">
                                        <ChevronLeft className="h-5 w-5 mr-1" />
                                        Trước
                                    </Button>
                                    <Button onClick={handleNextPage} disabled={currentPage >= totalPages} variant="outline" className="border-gray-300 hover:bg-gray-100">
                                        Sau
                                        <ChevronRight className="h-5 w-5 ml-1" />
                                    </Button>
                                </div>
                            </div>
                        </>
                    )}
                </div>
            </div>
        </Layout>
    );
};

export default BookingHistory;

import { useState, useEffect, useMemo } from 'react'
import { Calendar, Clock, CheckCircle, User } from 'lucide-react'
import Layout from '../../components/layout/Layout'
import Loading from '../../components/ui/Loading'
import { patientService } from '../../services/apiServices'
import { useAuth } from '../../context/auth-context'
import toast from 'react-hot-toast'
import StatCard from '../../components/ui/StatCard'
import BookingCard from './patient-dashboard/booking-card'
import BookingDetailCard from './patient-dashboard/booking-detail-card'
import BookingPagination from './patient-dashboard/booking-pagination'

const PAGE_SIZE = 5
const STATUS_ORDER = { waiting: 1, confirmed: 2, completed: 3, cancelled: 4 }
const UPCOMING_STATUSES = ['waiting', 'confirmed']
const TABS = [
    { id: 'overview', label: 'Tổng quan' },
    { id: 'appointments', label: 'Lịch hẹn' },
]

const EmptyPanel = ({ icon: Icon, title, hint }) => (
    <div className="card flex flex-col items-center justify-center py-16 text-center">
        <Icon className="mb-4 h-16 w-16 text-gray-400" aria-hidden="true" />
        <h3 className="text-xl font-semibold">{title}</h3>
        <p className="mt-2 text-ink-muted">{hint}</p>
    </div>
)

const PatientDashboard = () => {
    const { user } = useAuth()
    const [allBookings, setAllBookings] = useState([])
    const [loading, setLoading] = useState(true)
    const [currentPage, setCurrentPage] = useState(1)
    const [totalPages, setTotalPages] = useState(1)
    const [activeTab, setActiveTab] = useState('overview')
    const [selectedBooking, setSelectedBooking] = useState(null)
    const [loadingDetail, setLoadingDetail] = useState(false)

    useEffect(() => {
        if (!user) return
        const fetchAllBookings = async () => {
            setLoading(true)
            try {
                const response = await patientService.getHistoryBooking(1, 1000)
                const fetched = response.data.data || []
                if (Array.isArray(fetched)) {
                    fetched.sort((a, b) => (STATUS_ORDER[a.booking_status] || 99) - (STATUS_ORDER[b.booking_status] || 99))
                    setAllBookings(fetched)
                    setTotalPages(Math.ceil(fetched.length / PAGE_SIZE))
                } else {
                    setAllBookings([])
                    setTotalPages(1)
                }
            } catch (error) {
                console.error('Error fetching all bookings:', error)
                toast.error('Lỗi khi tải dữ liệu đặt hẹn')
            } finally {
                setLoading(false)
            }
        }
        fetchAllBookings()
    }, [user])

    const paginatedBookings = useMemo(
        () => allBookings.slice((currentPage - 1) * PAGE_SIZE, currentPage * PAGE_SIZE),
        [allBookings, currentPage]
    )

    const stats = useMemo(() => {
        const isUpcoming = (booking) => UPCOMING_STATUSES.includes(booking.booking_status)
        return {
            total: allBookings.length,
            completed: allBookings.filter((booking) => booking.booking_status === 'completed').length,
            upcoming: allBookings.filter(isUpcoming).length,
            nextAppointment: allBookings.find(isUpcoming),
        }
    }, [allBookings])

    const handlePageChange = (page) => {
        if (page >= 1 && page <= totalPages) setCurrentPage(page)
    }

    const handleBookingClick = async (booking) => {
        if (selectedBooking?.queue_id === booking.queue_id) {
            setSelectedBooking(null)
            return
        }
        setLoadingDetail(true)
        setSelectedBooking(null)
        try {
            const response = await patientService.getBookingDetail(booking.queue_id)
            setSelectedBooking(response.data)
        } catch (error) {
            console.error('Error fetching booking detail:', error)
            toast.error('Lỗi khi tải chi tiết lịch hẹn')
            setSelectedBooking(null)
        } finally {
            setLoadingDetail(false)
        }
    }

    const renderBookingCard = (booking) => (
        <BookingCard
            key={booking.queue_id}
            booking={booking}
            onClick={() => handleBookingClick(booking)}
            isSelected={selectedBooking?.queue_id === booking.queue_id}
        />
    )

    return (
        <Layout>
            <div className="py-8">
                <div className="page-container space-y-6">
                    <section className="rounded-lg bg-brand p-6 text-on-brand sm:p-8">
                        <h1 className="text-3xl font-bold sm:text-4xl">Chào mừng, {user?.full_name || 'Bệnh nhân'}!</h1>
                        <p className="mt-2 text-primary-100">Đây là không gian quản lý sức khỏe cá nhân của bạn.</p>
                    </section>

                    <div role="tablist" aria-label="Bảng điều khiển bệnh nhân" className="flex gap-6 border-b border-line">
                        {TABS.map(({ id, label }) => (
                            <button
                                key={id}
                                id={`patient-tab-${id}`}
                                role="tab"
                                type="button"
                                aria-selected={activeTab === id}
                                aria-controls="patient-tabpanel"
                                onClick={() => setActiveTab(id)}
                                className={`min-h-touch border-b-2 px-1 text-sm font-medium ${
                                    activeTab === id ? 'border-brand text-primary-700' : 'border-transparent text-ink-muted hover:text-ink'
                                }`}
                            >
                                {label}
                            </button>
                        ))}
                    </div>

                    <div id="patient-tabpanel" role="tabpanel" aria-labelledby={`patient-tab-${activeTab}`}>
                        {activeTab === 'overview' && (
                            <div className="space-y-8">
                                <div className="grid grid-cols-1 gap-4 md:grid-cols-3">
                                    <StatCard title="Tổng số lịch hẹn" value={stats.total} icon={Calendar} color="blue" />
                                    <StatCard title="Lịch hẹn sắp tới" value={stats.upcoming} icon={Clock} color="yellow" />
                                    <StatCard title="Lịch đã hoàn thành" value={stats.completed} icon={CheckCircle} color="green" />
                                </div>
                                {stats.nextAppointment && (
                                    <div>
                                        <h2 className="mb-4 text-xl font-bold">Lịch hẹn sắp tới</h2>
                                        {renderBookingCard(stats.nextAppointment)}
                                    </div>
                                )}
                            </div>
                        )}

                        {activeTab === 'appointments' && (
                            <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
                                <div>
                                    {loading ? (
                                        <div className="py-20"><Loading text="Đang tải lịch hẹn..." /></div>
                                    ) : paginatedBookings.length > 0 ? (
                                        <>
                                            <div className="space-y-3">{paginatedBookings.map(renderBookingCard)}</div>
                                            <BookingPagination currentPage={currentPage} totalPages={totalPages} onPageChange={handlePageChange} />
                                        </>
                                    ) : (
                                        <EmptyPanel icon={Calendar} title="Không tìm thấy lịch hẹn" hint="Bạn chưa có lịch sử đặt hẹn nào." />
                                    )}
                                </div>
                                <div className="lg:col-span-2" aria-live="polite">
                                    {loadingDetail ? (
                                        <div className="py-20"><Loading size="sm" text="" /></div>
                                    ) : selectedBooking ? (
                                        <BookingDetailCard booking={selectedBooking} />
                                    ) : (
                                        <EmptyPanel icon={User} title="Chọn một lịch hẹn" hint="Chi tiết sẽ được hiển thị ở đây." />
                                    )}
                                </div>
                            </div>
                        )}
                    </div>
                </div>
            </div>
        </Layout>
    )
}

export default PatientDashboard

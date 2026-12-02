import { ArrowLeft, ShieldCheck } from 'lucide-react'
import Layout from '../../components/layout/Layout'
import useBookingForm from './booking-form/use-booking-form'
import ServiceSummaryCard from './booking-form/service-summary-card'
import DoctorPicker from './booking-form/doctor-picker'
import SchedulePicker, { NotesField } from './booking-form/schedule-picker'
import CheckoutSummary from './booking-form/checkout-summary'

const BookingForm = () => {
    const form = useBookingForm()

    return (
        <Layout>
            <div className="py-8">
                <div className="page-container max-w-5xl space-y-6">
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <button
                            type="button"
                            onClick={() => form.navigate(-1)}
                            className="inline-flex min-h-touch items-center text-sm font-medium text-gray-700 hover:text-primary-700"
                        >
                            <ArrowLeft className="mr-1.5 h-4 w-4" aria-hidden="true" />
                            Quay lại danh mục
                        </button>
                        <span className="inline-flex items-center gap-1.5 rounded-full border border-success-200 bg-success-50 px-3 py-1 text-xs font-semibold text-success-800">
                            <ShieldCheck className="h-4 w-4" aria-hidden="true" />
                            Bảo mật thanh toán & Giữ chỗ tức thì
                        </span>
                    </div>

                    <div>
                        <h1 className="text-2xl font-extrabold sm:text-3xl">Đặt Lịch Khám & Hẹn Giờ Thông Minh</h1>
                        <p className="mt-1 text-sm text-ink-muted">Chọn bác sĩ chuyên khoa và khung giờ thuận tiện nhất cho bạn.</p>
                    </div>

                    <div className="grid grid-cols-1 items-start gap-6 lg:grid-cols-12">
                        <div className="space-y-6 lg:col-span-8">
                            <ServiceSummaryCard
                                service={form.service}
                                serviceLoading={form.serviceLoading}
                                serviceError={form.serviceError}
                                onChooseService={() => form.navigate('/patient/service-registration')}
                            />
                            <DoctorPicker selectedDoctor={form.selectedDoctor} onSelect={form.setSelectedDoctor} />
                            <SchedulePicker
                                selectedDate={form.selectedDate}
                                onDateChange={form.setSelectedDate}
                                selectedTimeSlot={form.selectedTimeSlot}
                                onTimeSlotChange={form.setSelectedTimeSlot}
                            />
                            <NotesField notes={form.notes} onChange={form.setNotes} />
                        </div>
                        <div className="lg:col-span-4">
                            <CheckoutSummary
                                user={form.user}
                                service={form.service}
                                serviceLoading={form.serviceLoading}
                                doctor={form.selectedDoctor}
                                date={form.selectedDate}
                                timeSlot={form.selectedTimeSlot}
                                loading={form.loading}
                                onSubmit={form.submit}
                            />
                        </div>
                    </div>
                </div>
            </div>
        </Layout>
    )
}

export default BookingForm

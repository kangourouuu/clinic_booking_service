import { CreditCard } from 'lucide-react'
import Button from '../../../components/ui/Button'
import { formatVnd } from './booking-options'

const SummaryRow = ({ label, children }) => (
    <div className="flex justify-between gap-4 border-b border-line pb-2">
        <span className="text-ink-muted">{label}</span>
        <span className="text-right font-semibold">{children}</span>
    </div>
)

const CheckoutSummary = ({ user, service, serviceLoading, doctor, date, timeSlot, loading, onSubmit }) => {
    const price = service ? formatVnd(service.cost) : '—'
    return (
        <aside className="overflow-hidden rounded-lg border border-line bg-surface shadow-elevation-2 lg:sticky lg:top-24">
            <div className="bg-brand p-5 text-on-brand">
                <span className="text-xs font-bold uppercase tracking-wider text-primary-100">Xác nhận lịch hẹn</span>
                <h2 className="mt-1 text-xl font-bold">Chi tiết đặt hẹn</h2>
            </div>
            <div className="space-y-4 p-5">
                <div className="space-y-3 text-sm">
                    <SummaryRow label="Bệnh nhân">{user?.name || user?.full_name || 'Tôi'}</SummaryRow>
                    <SummaryRow label="Bác sĩ">{doctor?.name}</SummaryRow>
                    <SummaryRow label="Địa điểm">{doctor?.room}</SummaryRow>
                    <SummaryRow label="Thời gian">{timeSlot} • {date}</SummaryRow>
                </div>
                <div className="space-y-2 text-sm text-gray-700">
                    <div className="flex justify-between"><span>Phí dịch vụ</span><span>{price}</span></div>
                    <div className="flex justify-between"><span>Phí đặt chỗ trực tuyến</span><span className="font-semibold text-success-700">Miễn phí</span></div>
                    <div className="flex justify-between border-t border-line pt-2 text-lg font-black text-ink">
                        <span>Tổng thanh toán</span><span className="text-primary-700">{price}</span>
                    </div>
                </div>
                <Button onClick={onSubmit} loading={loading} disabled={!service || serviceLoading} size="lg" className="w-full gap-2">
                    <CreditCard className="h-5 w-5" aria-hidden="true" />
                    Xác nhận & Thanh toán ngay
                </Button>
                <p className="text-center text-xs text-ink-muted">
                    Khóa vị trí tức thì 15 phút. Hoàn tiền 100% nếu phiên hẹn bị quá hạn hoặc hủy hợp lệ.
                </p>
            </div>
        </aside>
    )
}

export default CheckoutSummary

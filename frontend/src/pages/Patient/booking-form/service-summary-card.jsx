import { AlertCircle } from 'lucide-react'
import Button from '../../../components/ui/Button'
import { formatVnd } from './booking-options'

const ServiceSummaryCard = ({ service, serviceLoading, serviceError, onChooseService }) => (
    <section className="card space-y-3">
        <div className="flex items-center justify-between gap-3">
            <h2 className="text-base font-semibold">Dịch vụ đã chọn</h2>
            {service && <span className="font-mono text-lg font-bold text-primary-700">{formatVnd(service.cost)}</span>}
        </div>
        {serviceLoading ? (
            <p role="status" className="rounded-lg border border-line bg-gray-50 p-4 text-sm text-ink-muted">
                Đang tải thông tin dịch vụ...
            </p>
        ) : service ? (
            <div className="rounded-lg border border-primary-100 bg-primary-50 p-4">
                <h3 className="text-base font-bold text-ink">{service.service_name}</h3>
                <p className="mt-1 text-xs text-gray-700">Mã dịch vụ: {service.service_code || 'N/A'}</p>
            </div>
        ) : (
            <div role="alert" className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-error-200 bg-error-50 p-4">
                <p className="flex items-center gap-2 text-sm text-error-800">
                    <AlertCircle className="h-4 w-4 shrink-0" aria-hidden="true" />
                    {serviceError || 'Không thể tải thông tin dịch vụ.'}
                </p>
                <Button type="button" size="sm" variant="outline" onClick={onChooseService}>Chọn dịch vụ</Button>
            </div>
        )}
    </section>
)

export default ServiceSummaryCard

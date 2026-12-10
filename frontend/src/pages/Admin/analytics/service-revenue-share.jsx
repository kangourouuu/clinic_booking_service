import { serviceBreakdown } from './analytics-sample-data'

const ServiceRevenueShare = () => (
    <section className="card lg:col-span-5">
        <div className="mb-3 border-b border-line pb-3">
            <h3 className="text-base font-bold">Cơ Cấu Doanh Thu Dịch Vụ</h3>
            <p className="text-xs text-ink-muted">Phân bổ doanh thu theo danh mục lâm sàng</p>
        </div>
        <ul className="space-y-3.5">
            {serviceBreakdown.map(({ name, revenue, share }) => (
                <li key={name} className="space-y-1">
                    <div className="flex flex-wrap justify-between gap-x-3 text-xs">
                        <span className="font-bold">{name}</span>
                        <span className="font-mono font-bold">{revenue} ({share}%)</span>
                    </div>
                    <div
                        role="progressbar"
                        aria-label={name}
                        aria-valuenow={share}
                        aria-valuemin={0}
                        aria-valuemax={100}
                        className="h-2 w-full overflow-hidden rounded-full bg-gray-100"
                    >
                        <div className="h-full rounded-full bg-brand" style={{ width: `${share}%` }} />
                    </div>
                </li>
            ))}
        </ul>
    </section>
)

export default ServiceRevenueShare

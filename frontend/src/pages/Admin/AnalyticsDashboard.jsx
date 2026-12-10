import KpiCards from './analytics/kpi-cards'
import WeeklyTrendChart from './analytics/weekly-trend-chart'
import ServiceRevenueShare from './analytics/service-revenue-share'
import DoctorWorkloadTable from './analytics/doctor-workload-table'

const TIME_RANGES = ['Hôm nay', 'Tuần này', 'Tháng này']

const AnalyticsDashboard = () => (
    <div className="space-y-6">
        <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
            <div>
                <div className="flex flex-wrap items-center gap-2.5">
                    <h2 className="text-2xl font-black">Tổng Quan Doanh Thu & Hiệu Suất Vận Hành</h2>
                    <span className="inline-flex items-center rounded-full border border-warning-300 bg-warning-100 px-2.5 py-0.5 text-xs font-bold text-warning-800">
                        Dữ liệu mẫu (Sample Data)
                    </span>
                </div>
                <p className="mt-1 text-xs text-warning-800 sm:text-sm">
                    Dữ liệu minh họa (Sample Data) — đang chờ API thống kê thực tế.
                </p>
            </div>
            <div
                role="group"
                aria-label="Bộ lọc thời gian"
                title="Bộ lọc chưa khả dụng với dữ liệu mẫu"
                className="inline-flex self-start rounded-md bg-gray-200 p-1 text-xs font-bold"
            >
                {TIME_RANGES.map((range) => (
                    <button
                        key={range}
                        type="button"
                        disabled
                        aria-pressed={range === 'Tuần này'}
                        className={`cursor-not-allowed rounded-sm px-3 py-1.5 text-gray-600 ${range === 'Tuần này' ? 'bg-surface shadow-elevation-1' : ''}`}
                    >
                        {range}
                    </button>
                ))}
            </div>
        </div>

        <KpiCards />
        <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
            <WeeklyTrendChart />
            <ServiceRevenueShare />
        </div>
        <DoctorWorkloadTable />
    </div>
)

export default AnalyticsDashboard

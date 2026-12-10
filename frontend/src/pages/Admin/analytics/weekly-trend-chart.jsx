import { motion } from 'framer-motion'
import { weeklyTrend } from './analytics-sample-data'

const WeeklyTrendChart = () => (
    <section className="card lg:col-span-7">
        <div className="mb-4 flex flex-wrap items-center justify-between gap-2 border-b border-line pb-4">
            <div>
                <h3 className="text-base font-bold">Lượng Bệnh Nhân Đặt Khám Theo Ngày</h3>
                <p className="text-xs text-ink-muted">Xu hướng khám trong 7 ngày gần nhất</p>
            </div>
            <span className="rounded-md bg-primary-100 px-2.5 py-1 text-xs font-bold text-primary-800">TB: 49 ca/ngày</span>
        </div>
        <ul className="flex items-end justify-between gap-2 pt-2 sm:gap-3">
            {weeklyTrend.map((item, index) => (
                <li key={item.day} className="flex min-w-0 flex-1 flex-col items-center gap-2">
                    <span className="font-mono text-xs font-bold text-gray-700">{item.count}</span>
                    <div className="flex h-44 w-full items-end overflow-hidden rounded-md bg-gray-100 p-1">
                        <motion.div
                            initial={{ height: 0 }}
                            animate={{ height: item.height }}
                            transition={{ duration: 0.5, delay: index * 0.04 }}
                            className="w-full rounded-sm bg-brand"
                        />
                    </div>
                    <span className="text-xs font-medium text-gray-700">{item.day}</span>
                </li>
            ))}
        </ul>
    </section>
)

export default WeeklyTrendChart

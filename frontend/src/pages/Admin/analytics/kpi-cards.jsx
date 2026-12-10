import { ArrowUpRight } from 'lucide-react'
import { kpis } from './analytics-sample-data'

const KpiCards = () => (
    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {kpis.map(({ title, value, change, icon: Icon, tone }) => (
            <div key={title} className="card">
                <div className="flex items-center justify-between gap-2">
                    <span className="text-xs font-bold uppercase text-ink-muted">{title}</span>
                    <span className={`rounded-md p-2.5 ${tone}`}><Icon className="h-5 w-5" aria-hidden="true" /></span>
                </div>
                <div className="mt-3 text-2xl font-black">{value}</div>
                <div className="mt-1 flex items-center text-xs font-bold text-success-700">
                    <ArrowUpRight className="mr-0.5 h-3.5 w-3.5" aria-hidden="true" />
                    {change} so với kỳ trước
                </div>
            </div>
        ))}
    </div>
)

export default KpiCards

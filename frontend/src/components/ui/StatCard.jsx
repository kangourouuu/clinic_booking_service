import { TONES } from './tones'

const StatCard = ({ title, value, icon: Icon, color }) => (
    <div className="card flex h-full items-center justify-between">
        <div>
            <p className="text-sm font-medium text-ink-muted">{title}</p>
            <p className="text-3xl font-bold">{value}</p>
        </div>
        <span className={`rounded-full p-3 ${TONES[color].soft}`}>
            <Icon className="h-6 w-6" aria-hidden="true" />
        </span>
    </div>
)

export default StatCard

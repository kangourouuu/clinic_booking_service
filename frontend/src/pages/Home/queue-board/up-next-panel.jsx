import { CheckCircle2, Clock, Users } from 'lucide-react'
import { maskName, ticketLabel } from './queue-board-format'

const UpNextPanel = ({ upNext, completed }) => (
    <div className="flex flex-col gap-6">
        <section aria-labelledby="up-next-title" className="flex flex-1 flex-col rounded-lg border border-line bg-surface p-5 md:p-6">
            <div className="mb-3 flex flex-wrap items-center justify-between gap-2 border-b border-line pb-3">
                <h2 id="up-next-title" className="flex items-center gap-2 text-base font-bold md:text-lg">
                    <Users className="h-5 w-5 text-primary-400" aria-hidden="true" />
                    CHUẨN BỊ • UP NEXT
                </h2>
                <span className="rounded-full bg-primary-100 px-2.5 py-1 text-xs font-semibold text-primary-800">
                    {upNext.length} người đang đợi
                </span>
            </div>
            {upNext.length === 0 ? (
                <p className="py-8 text-center text-sm text-ink-muted">Không có bệnh nhân chờ</p>
            ) : (
                <ol className="max-h-[340px] space-y-2.5 overflow-y-auto">
                    {upNext.slice(0, 5).map((item, index) => (
                        <li key={item.queue_id || index} className="flex items-center justify-between gap-3 rounded-md border border-line bg-canvas p-3.5">
                            <div className="flex min-w-0 items-center gap-3">
                                <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-md bg-gray-200 font-mono text-xs font-bold">{index + 1}</span>
                                <div className="min-w-0">
                                    <div className="truncate text-base font-bold">{maskName(item.patient_name)}</div>
                                    <div className="truncate text-xs text-ink-muted">{item.service_name || 'Dịch vụ khám'}</div>
                                </div>
                            </div>
                            <div className="shrink-0 text-right">
                                <span className="font-mono text-lg font-black text-primary-400">{ticketLabel(item)}</span>
                                <div className="flex items-center justify-end gap-1 text-xs text-ink-muted">
                                    <Clock className="h-3 w-3" aria-hidden="true" />
                                    ~{(index + 1) * 15} phút
                                </div>
                            </div>
                        </li>
                    ))}
                </ol>
            )}
        </section>

        <section aria-labelledby="completed-title" className="rounded-lg border border-line bg-surface p-4">
            <div className="mb-2 flex items-center justify-between border-b border-line pb-2 text-xs font-bold uppercase tracking-wider text-ink-muted">
                <h2 id="completed-title" className="flex text-xs items-center gap-1.5 text-success-400">
                    <CheckCircle2 className="h-4 w-4" aria-hidden="true" />
                    Vừa hoàn thành
                </h2>
                <span>{completed.length} lượt</span>
            </div>
            <div className="flex flex-wrap items-center gap-2 py-1">
                {completed.length === 0 ? (
                    <span className="text-xs text-ink-muted">Chưa có lượt hoàn thành hôm nay</span>
                ) : (
                    completed.slice(0, 4).map((entry, index) => (
                        <span key={entry.queue_id || index} className="rounded-md bg-success-100 px-3 py-1.5 font-mono text-xs font-bold text-success-800">
                            ✓ {ticketLabel(entry)}
                        </span>
                    ))
                )}
            </div>
        </section>
    </div>
)

export default UpNextPanel

import { motion, AnimatePresence } from 'framer-motion'
import { Activity, Stethoscope, Users } from 'lucide-react'
import { maskName, ticketLabel } from './queue-board-format'

const NowServingPanel = ({ nowServing }) => (
    <section aria-labelledby="now-serving-title" className="flex flex-col justify-between rounded-lg border-2 border-primary-400 bg-surface p-6 md:p-8">
        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-line pb-4">
            <h2 id="now-serving-title" className="inline-flex items-center gap-2 rounded-full bg-primary-100 px-4 py-1.5 text-sm font-bold uppercase tracking-wider text-primary-800">
                <Activity className="h-4 w-4" aria-hidden="true" />
                ĐANG PHỤC VỤ • NOW SERVING
            </h2>
            <span className="text-sm text-ink-muted">
                Phòng khám: <strong className="text-ink">{nowServing?.room_number || 'Phòng 101'}</strong>
            </span>
        </div>

        <div aria-live="polite" className="my-auto py-8 text-center">
            <AnimatePresence mode="wait">
                {nowServing ? (
                    <motion.div
                        key={nowServing.queue_id || nowServing.queue_number}
                        initial={{ opacity: 0, y: 12 }}
                        animate={{ opacity: 1, y: 0 }}
                        exit={{ opacity: 0 }}
                        transition={{ duration: 0.25 }}
                    >
                        <div className="font-mono text-board font-black tracking-tighter text-primary-400">{ticketLabel(nowServing)}</div>
                        <div className="mt-4 text-3xl font-bold md:text-4xl">{maskName(nowServing.patient_name)}</div>
                        <div className="mt-2 text-lg font-medium text-ink-muted md:text-xl">{nowServing.service_name || 'Khám tổng quát'}</div>
                    </motion.div>
                ) : (
                    <div className="flex flex-col items-center gap-3 py-12 text-xl font-medium text-ink-muted">
                        <Users className="h-16 w-16 opacity-40" aria-hidden="true" />
                        <span>Đang chờ gọi số tiếp theo...</span>
                    </div>
                )}
            </AnimatePresence>
        </div>

        <div className="flex items-center justify-between gap-3 rounded-lg border border-line bg-canvas p-4">
            <div className="flex items-center gap-3">
                <span className="rounded-md bg-primary-100 p-2.5 text-primary-700"><Stethoscope className="h-6 w-6" aria-hidden="true" /></span>
                <div>
                    <p className="text-xs font-semibold uppercase text-ink-muted">Bác sĩ phụ trách</p>
                    <p className="text-base font-bold">{nowServing?.doctor_name || 'BS. Nguyễn Văn A (CKI)'}</p>
                </div>
            </div>
            <div className="text-right">
                <p className="text-xs font-semibold uppercase text-ink-muted">Trạng thái</p>
                <span className="inline-flex items-center gap-1.5 rounded-full bg-success-100 px-2.5 py-1 text-xs font-bold text-success-800">
                    <span className="h-1.5 w-1.5 rounded-full bg-success-400" aria-hidden="true" />
                    Đang khám
                </span>
            </div>
        </div>
    </section>
)

export default NowServingPanel

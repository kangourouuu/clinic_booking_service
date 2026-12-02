import { useState } from 'react'
import { Sparkles } from 'lucide-react'
import useQueueBoard from '../../hooks/useQueueBoard'
import QueueBoardHeader from './queue-board/queue-board-header'
import NowServingPanel from './queue-board/now-serving-panel'
import UpNextPanel from './queue-board/up-next-panel'

const QueueBoardPage = () => {
    const [soundEnabled, setSoundEnabled] = useState(true)
    const { nowServing, upNext, completed, totalToday, isConnected } = useQueueBoard(soundEnabled)

    return (
        <div data-theme="dark" className="flex min-h-screen select-none flex-col gap-6 bg-canvas p-4 text-ink md:p-8">
            <QueueBoardHeader
                isConnected={isConnected}
                soundEnabled={soundEnabled}
                onToggleSound={() => setSoundEnabled((value) => !value)}
            />
            <main className="grid flex-1 grid-cols-1 gap-6 lg:grid-cols-12">
                <div className="flex flex-col lg:col-span-7 [&>section]:flex-1">
                    <NowServingPanel nowServing={nowServing} />
                </div>
                <div className="flex flex-col lg:col-span-5 [&>div]:flex-1">
                    <UpNextPanel upNext={upNext} completed={completed} />
                </div>
            </main>
            <footer className="flex flex-wrap items-center justify-between gap-2 border-t border-line pt-4 text-sm text-ink-muted">
                <div className="flex items-center gap-6">
                    <span>Tổng lượt khám hôm nay: <strong className="text-ink">{totalToday}</strong></span>
                    <span>Đang chờ: <strong className="text-ink">{upNext.length}</strong></span>
                </div>
                <span className="flex items-center gap-1">
                    <Sparkles className="h-3.5 w-3.5 text-primary-400" aria-hidden="true" />
                    Hệ thống gọi số tự động • MediCare Healthcare System
                </span>
            </footer>
        </div>
    )
}

export default QueueBoardPage

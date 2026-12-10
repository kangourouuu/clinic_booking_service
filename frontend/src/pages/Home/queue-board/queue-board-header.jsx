import { useEffect, useState } from 'react'
import { Building2, Maximize, Minimize, Volume2, VolumeX } from 'lucide-react'

const iconButton = 'flex min-h-touch min-w-touch items-center justify-center rounded-md hover:bg-gray-200'

const QueueBoardHeader = ({ isConnected, soundEnabled, onToggleSound }) => {
    const [now, setNow] = useState(new Date())
    const [isFullscreen, setIsFullscreen] = useState(false)

    useEffect(() => {
        const timer = setInterval(() => setNow(new Date()), 1000)
        return () => clearInterval(timer)
    }, [])

    useEffect(() => {
        const sync = () => setIsFullscreen(Boolean(document.fullscreenElement))
        document.addEventListener('fullscreenchange', sync)
        return () => document.removeEventListener('fullscreenchange', sync)
    }, [])

    const toggleFullscreen = () => {
        if (document.fullscreenElement) {
            document.exitFullscreen?.().catch(() => {})
        } else {
            document.documentElement.requestFullscreen?.().catch(() => {})
        }
    }

    return (
        <header className="flex flex-wrap items-center justify-between gap-4 border-b border-line pb-4">
            <div className="flex items-center gap-4">
                <span className="rounded-lg bg-brand p-3 text-on-brand"><Building2 className="h-8 w-8" aria-hidden="true" /></span>
                <div>
                    <h1 className="text-2xl font-extrabold tracking-tight md:text-3xl">MEDICARE CLINIC</h1>
                    <p className="flex items-center gap-2 text-sm font-medium text-ink-muted">
                        BẢNG ĐIỀU HÀNH HÀNG ĐỢI KHÁM BỆNH
                        <span className={`h-2 w-2 rounded-full ${isConnected ? 'bg-success-400' : 'bg-warning-400'}`} aria-hidden="true" />
                        <span className={isConnected ? 'text-success-400' : 'text-warning-400'}>{isConnected ? 'LIVE' : 'SYNCING'}</span>
                    </p>
                </div>
            </div>
            <div className="flex items-center gap-6">
                <div className="text-right">
                    <div className="font-mono text-3xl font-bold tracking-widest text-primary-400 md:text-4xl">
                        {now.toLocaleTimeString('vi-VN', { hour12: false })}
                    </div>
                    <div className="text-sm text-ink-muted">
                        {now.toLocaleDateString('vi-VN', { weekday: 'long', day: '2-digit', month: '2-digit', year: 'numeric' })}
                    </div>
                </div>
                <div className="flex items-center gap-1 rounded-lg border border-line bg-surface p-1">
                    <button
                        type="button"
                        onClick={onToggleSound}
                        aria-pressed={soundEnabled}
                        aria-label="Bật/Tắt âm báo"
                        className={`${iconButton} ${soundEnabled ? 'text-primary-400' : 'text-ink-muted'}`}
                    >
                        {soundEnabled ? <Volume2 className="h-5 w-5" aria-hidden="true" /> : <VolumeX className="h-5 w-5" aria-hidden="true" />}
                    </button>
                    <button type="button" onClick={toggleFullscreen} aria-label="Toàn màn hình" className={`${iconButton} text-ink-muted`}>
                        {isFullscreen ? <Minimize className="h-5 w-5" aria-hidden="true" /> : <Maximize className="h-5 w-5" aria-hidden="true" />}
                    </button>
                </div>
            </div>
        </header>
    )
}

export default QueueBoardHeader

import { useState, useEffect, useCallback, useRef } from 'react'
import useWebSocket from './useWebSocket'
import api from '../services/api'
import { getWebSocketUrl } from '../utils/ws-url'

const POLL_INTERVAL_MS = 15000

const playChime = () => {
    try {
        const ctx = new (window.AudioContext || window.webkitAudioContext)()
        const osc = ctx.createOscillator()
        const gain = ctx.createGain()
        osc.type = 'sine'
        osc.frequency.setValueAtTime(587.33, ctx.currentTime)
        osc.frequency.setValueAtTime(880, ctx.currentTime + 0.15)
        gain.gain.setValueAtTime(0.15, ctx.currentTime)
        gain.gain.exponentialRampToValueAtTime(0.001, ctx.currentTime + 0.6)
        osc.connect(gain)
        gain.connect(ctx.destination)
        osc.start()
        osc.stop(ctx.currentTime + 0.6)
    } catch (error) {
        console.warn('Audio chime error:', error)
    }
}

const useQueueBoard = (soundEnabled) => {
    const [board, setBoard] = useState({ nowServing: null, upNext: [], completed: [], totalToday: 0 })
    const soundEnabledRef = useRef(soundEnabled)
    soundEnabledRef.current = soundEnabled

    const fetchBoard = useCallback(async () => {
        try {
            const { data } = await api.get('/v1/queues/board')
            if (!data) return
            setBoard({
                nowServing: data.now_serving || null,
                upNext: data.up_next || [],
                completed: data.completed || [],
                totalToday: data.total_in_queue || 0,
            })
        } catch (error) {
            console.error('Failed to fetch queue board data:', error)
        }
    }, [])

    useEffect(() => {
        fetchBoard()
        const poller = setInterval(fetchBoard, POLL_INTERVAL_MS)
        return () => clearInterval(poller)
    }, [fetchBoard])

    const { isConnected } = useWebSocket(getWebSocketUrl('/ws/queues'), {
        onMessage: () => {
            if (soundEnabledRef.current) playChime()
            fetchBoard()
        },
    })

    return { ...board, isConnected }
}

export default useQueueBoard

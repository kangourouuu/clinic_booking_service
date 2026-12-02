import { useState, useEffect, useRef, useCallback } from 'react'

const useWebSocket = (url, options = {}) => {
    const [isConnected, setIsConnected] = useState(false)
    const [lastMessage, setLastMessage] = useState(null)
    const [error, setError] = useState(null)
    const wsRef = useRef(null)

    const {
        onMessage,
        onOpen,
        onClose,
        onError,
        reconnectAttempts = Infinity,
        reconnectInterval = 10000,
        shouldReconnect = true
    } = options

    const onMessageRef = useRef(onMessage)
    const onOpenRef = useRef(onOpen)
    const onCloseRef = useRef(onClose)
    const onErrorRef = useRef(onError)

    useEffect(() => {
        onMessageRef.current = onMessage
        onOpenRef.current = onOpen
        onCloseRef.current = onClose
        onErrorRef.current = onError
    }, [onMessage, onOpen, onClose, onError])

    const reconnectAttemptsRef = useRef(0)
    const reconnectTimeoutRef = useRef(null)
    const connectTimeoutRef = useRef(null)
    const unmountedRef = useRef(false)

    const connect = useCallback(() => {
        if (unmountedRef.current) return
        try {
            if (wsRef.current && (wsRef.current.readyState === WebSocket.CONNECTING || wsRef.current.readyState === WebSocket.OPEN)) {
                return
            }

            if (wsRef.current) {
                wsRef.current.close()
                wsRef.current = null
            }

            wsRef.current = new WebSocket(url)

            wsRef.current.onopen = (event) => {
                setIsConnected(true)
                setError(null)
                reconnectAttemptsRef.current = 0
                onOpenRef.current?.(event)
            }

            wsRef.current.onmessage = (event) => {
                try {
                    const data = JSON.parse(event.data)
                    setLastMessage(data)
                    onMessageRef.current?.(data)
                } catch {
                    setLastMessage(event.data)
                    onMessageRef.current?.(event.data)
                }
            }

            wsRef.current.onclose = (event) => {
                setIsConnected(false)
                wsRef.current = null
                onCloseRef.current?.(event)

                if (!unmountedRef.current && shouldReconnect && event.code !== 1000 && reconnectAttemptsRef.current < reconnectAttempts) {
                    reconnectAttemptsRef.current++
                    const backoffDelay = Math.min(reconnectInterval * Math.pow(2, reconnectAttemptsRef.current - 1), 60000)

                    reconnectTimeoutRef.current = setTimeout(() => {
                        connect()
                    }, backoffDelay)
                }
            }

            wsRef.current.onerror = (event) => {
                setError(event)
                onErrorRef.current?.(event)
            }
        } catch (err) {
            setError(err)
        }
    }, [url, shouldReconnect, reconnectAttempts, reconnectInterval])

    const disconnect = useCallback(() => {
        if (connectTimeoutRef.current) {
            clearTimeout(connectTimeoutRef.current)
            connectTimeoutRef.current = null
        }

        if (reconnectTimeoutRef.current) {
            clearTimeout(reconnectTimeoutRef.current)
            reconnectTimeoutRef.current = null
        }

        if (wsRef.current) {
            if (wsRef.current.readyState === WebSocket.OPEN || wsRef.current.readyState === WebSocket.CONNECTING) {
                wsRef.current.close(1000, 'Disconnected by user')
            }
            wsRef.current = null
        }

        setIsConnected(false)
    }, [])

    const sendMessage = useCallback((message) => {
        if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) {
            const messageString = typeof message === 'string' ? message : JSON.stringify(message)
            wsRef.current.send(messageString)
            return true
        }
        return false
    }, [])

    const reconnect = useCallback(() => {
        reconnectAttemptsRef.current = 0
        disconnect()
        connectTimeoutRef.current = setTimeout(() => {
            connect()
        }, 1000)
    }, [disconnect, connect])

    useEffect(() => {
        unmountedRef.current = false
        const delay = import.meta.env.DEV ? 1000 : 0
        connectTimeoutRef.current = setTimeout(() => {
            connect()
        }, delay)

        return () => {
            unmountedRef.current = true
            disconnect()
        }
    }, [url, connect, disconnect])

    return {
        isConnected,
        lastMessage,
        error,
        sendMessage,
        connect,
        disconnect,
        reconnect
    }
}

export default useWebSocket

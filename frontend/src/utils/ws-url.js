export const getWebSocketUrl = (path) => {
    const apiBase = import.meta.env.VITE_API_BASE_URL
    if (apiBase && (apiBase.startsWith('http://') || apiBase.startsWith('https://'))) {
        const parsed = new URL(apiBase)
        const protocol = parsed.protocol === 'https:' ? 'wss:' : 'ws:'
        return `${protocol}//${parsed.host}${path}`
    }
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    return `${protocol}//${window.location.host}${path}`
}

export const maskName = (name) => {
    if (!name?.trim()) return 'Bệnh nhân'
    const parts = name.trim().split(/\s+/)
    if (parts.length === 1) return parts[0]
    return `${parts[0]} ${parts.slice(1).map((part) => part[0] + '***').join(' ')}`
}

export const ticketLabel = (entry) => entry.queue_number || `A-${entry.queue_id}`

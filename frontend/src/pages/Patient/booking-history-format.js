export const formatBookingDate = (dateString) => {
    if (!dateString) return 'N/A'
    const date = new Date(dateString)
    if (Number.isNaN(date.getTime())) return 'Ngày không hợp lệ'
    return date.toLocaleString('vi-VN', {
        day: '2-digit',
        month: '2-digit',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
    })
}

export const formatCost = (cost) =>
    cost?.toLocaleString('vi-VN', { style: 'currency', currency: 'VND' })

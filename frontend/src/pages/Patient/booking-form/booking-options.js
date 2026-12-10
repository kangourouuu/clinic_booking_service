export const TIME_SLOTS = [
    { id: '08:00', label: '08:00 AM', period: 'Sáng' },
    { id: '08:30', label: '08:30 AM', period: 'Sáng' },
    { id: '09:00', label: '09:00 AM', period: 'Sáng' },
    { id: '09:30', label: '09:30 AM', period: 'Sáng' },
    { id: '10:00', label: '10:00 AM', period: 'Sáng' },
    { id: '10:30', label: '10:30 AM', period: 'Sáng' },
    { id: '11:00', label: '11:00 AM', period: 'Sáng' },
    { id: '13:30', label: '01:30 PM', period: 'Chiều' },
    { id: '14:00', label: '02:00 PM', period: 'Chiều' },
    { id: '14:30', label: '02:30 PM', period: 'Chiều' },
    { id: '15:00', label: '03:00 PM', period: 'Chiều' },
    { id: '15:30', label: '03:30 PM', period: 'Chiều' },
    { id: '16:00', label: '04:00 PM', period: 'Chiều' },
    { id: '16:30', label: '04:30 PM', period: 'Chiều' },
]

export const DOCTORS = [
    {
        id: '11111111-1111-1111-1111-111111111111',
        name: 'BS. CKII Nguyễn Văn Hùng',
        specialty: 'Khoa Nội Tổng Quát',
        experience: '15 năm kinh nghiệm',
        room: 'Phòng 201'
    },
    {
        id: '22222222-2222-2222-2222-222222222222',
        name: 'ThS. BS Trần Thị Mai',
        specialty: 'Khoa Nhi & Tiêm chủng',
        experience: '10 năm kinh nghiệm',
        room: 'Phòng 104'
    },
    {
        id: '33333333-3333-3333-3333-333333333333',
        name: 'BS. CKI Lê Hoàng Nam',
        specialty: 'Khoa Tim Mạch & Huyết áp',
        experience: '12 năm kinh nghiệm',
        room: 'Phòng 302'
    },
]

export const formatVnd = (cost) => `${Number(cost).toLocaleString('vi-VN')} đ`

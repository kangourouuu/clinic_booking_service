const publicNav = [
    { name: 'Trang chủ', href: '/' },
    { name: 'Bảng gọi số Live', href: '/queue-board' },
    { name: 'Dịch vụ', href: '/patient/services' },
]

const navByRole = {
    patient: [
        { name: 'Dashboard', href: '/patient/dashboard' },
        { name: 'Đặt lịch hẹn', href: '/patient/booking/new' },
        { name: 'Đăng ký dịch vụ', href: '/patient/service-registration' },
        { name: 'Bảng gọi số Live', href: '/queue-board' },
    ],
    nurse: [
        { name: 'Dashboard', href: '/nurse/dashboard' },
        { name: 'Quản lý dịch vụ', href: '/nurse/services' },
        { name: 'Hàng đợi', href: '/nurse/queue' },
        { name: 'Bảng gọi số TV', href: '/queue-board' },
    ],
    doctor: [
        { name: 'Dashboard', href: '/doctor/dashboard' },
        { name: 'Lịch làm việc', href: '/doctor/schedule' },
        { name: 'Bệnh nhân', href: '/doctor/patients' },
        { name: 'Bảng gọi số TV', href: '/queue-board' },
    ],
    admin: [
        { name: 'Dashboard', href: '/admin/dashboard' },
        { name: 'Bảng gọi số TV', href: '/queue-board' },
    ],
}

export const getNavigationForRole = (isAuthenticated, role) =>
    (isAuthenticated && navByRole[role]) || publicNav

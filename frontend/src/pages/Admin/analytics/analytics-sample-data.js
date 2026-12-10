import { DollarSign, Calendar, Clock, CheckCircle2 } from 'lucide-react'

export const kpis = [
    { title: 'Tổng doanh thu', value: '48.500.000 đ', change: '+14.2%', icon: DollarSign, tone: 'bg-success-100 text-success-800' },
    { title: 'Lượt đặt khám', value: '142 lượt', change: '+8.5%', icon: Calendar, tone: 'bg-primary-100 text-primary-800' },
    { title: 'Đã hoàn thành', value: '118 ca', change: '+12.1%', icon: CheckCircle2, tone: 'bg-teal-100 text-teal-800' },
    { title: 'Thời gian chờ TB', value: '14 phút', change: '-3.2 phút', icon: Clock, tone: 'bg-warning-100 text-warning-800' },
]

export const serviceBreakdown = [
    { name: 'Khám Nội Tổng Quát', revenue: '18.250.000 đ', share: 38 },
    { name: 'Khám Nhi & Tiêm Chủng', revenue: '12.400.000 đ', share: 26 },
    { name: 'Khám Chuyên Khoa Tim Mạch', revenue: '9.800.000 đ', share: 20 },
    { name: 'Chẩn Đoán Hình Ảnh & Siêu Âm', revenue: '5.200.000 đ', share: 11 },
    { name: 'Xét Nghiệm Máu Định Kỳ', revenue: '2.850.000 đ', share: 5 },
]

export const doctorWorkload = [
    { name: 'BS. CKII Nguyễn Văn Hùng', specialty: 'Nội Tổng Quát', patients: 38, rating: '4.9 ★', status: 'Đang trực' },
    { name: 'ThS. BS Trần Thị Mai', specialty: 'Khoa Nhi', patients: 31, rating: '5.0 ★', status: 'Đang trực' },
    { name: 'BS. CKI Lê Hoàng Nam', specialty: 'Tim Mạch', patients: 26, rating: '4.8 ★', status: 'Đang trực' },
    { name: 'BS. Phạm Thu Trang', specialty: 'Xét Nghiệm', patients: 23, rating: '4.9 ★', status: 'Nghỉ ca' },
]

export const weeklyTrend = [
    { day: 'T2', count: 45, height: '70%' },
    { day: 'T3', count: 52, height: '82%' },
    { day: 'T4', count: 48, height: '75%' },
    { day: 'T5', count: 64, height: '100%' },
    { day: 'T6', count: 58, height: '90%' },
    { day: 'T7', count: 38, height: '60%' },
    { day: 'CN', count: 22, height: '35%' },
]

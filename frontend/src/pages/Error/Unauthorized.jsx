import { Shield } from 'lucide-react'
import StatusPage from '../../components/ui/StatusPage'

const Unauthorized = () => (
    <StatusPage
        icon={Shield}
        iconClassName="text-error-600"
        code="403"
        title="Không có quyền truy cập"
        message="Bạn không có quyền truy cập vào trang này. Vui lòng liên hệ quản trị viên nếu bạn cho rằng đây là lỗi."
    />
)

export default Unauthorized

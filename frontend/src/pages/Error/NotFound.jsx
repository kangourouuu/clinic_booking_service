import { AlertTriangle } from 'lucide-react'
import StatusPage from '../../components/ui/StatusPage'

const NotFound = () => (
    <StatusPage
        icon={AlertTriangle}
        iconClassName="text-primary-700"
        code="404"
        title="Không tìm thấy trang"
        message="Trang bạn đang tìm kiếm không tồn tại hoặc đã được di chuyển."
    />
)

export default NotFound

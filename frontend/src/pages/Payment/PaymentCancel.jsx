import { Link } from 'react-router-dom'
import { motion } from 'framer-motion'
import { XCircle, ArrowLeft, CreditCard } from 'lucide-react'
import Layout from '../../components/layout/Layout'
import { Card, CardContent } from '../../components/ui/Card'

const PaymentCancel = () => {
    return (
        <Layout>
            <div className="min-h-screen bg-canvas py-12 px-4">
                <div className="max-w-2xl mx-auto">
                    <motion.div
                        initial={{ opacity: 0, y: 20 }}
                        animate={{ opacity: 1, y: 0 }}
                        transition={{ duration: 0.6 }}
                        className="text-center"
                    >
                        {/* Cancel Icon */}
                        <div className="mb-8 flex justify-center">
                            <div className="bg-error-100 p-6 rounded-full">
                                <XCircle className="h-16 w-16 text-error-600" />
                            </div>
                        </div>

                        {/* Cancel Message */}
                        <h1 className="text-3xl font-bold text-gray-900 mb-4">
                            Thanh toán đã bị hủy
                        </h1>
                        <p className="text-gray-600 text-lg mb-8">
                            Bạn đã hủy quá trình thanh toán. Dịch vụ chưa được đăng ký.
                        </p>

                        {/* Info Card */}
                        <Card className="mb-8 text-left">
                            <CardContent className="p-6">
                                <h3 className="text-lg font-semibold mb-4">Thông tin</h3>
                                <div className="space-y-3">
                                    <div className="flex items-center space-x-3">
                                        <CreditCard className="h-5 w-5 text-gray-500" />
                                        <span>Không có khoản phí nào được tính</span>
                                    </div>
                                    <div className="flex items-center space-x-3">
                                        <ArrowLeft className="h-5 w-5 text-gray-500" />
                                        <span>Bạn có thể quay lại và thử lại bất cứ lúc nào</span>
                                    </div>
                                </div>
                            </CardContent>
                        </Card>

                        {/* Action Buttons */}
                        <div className="flex flex-col sm:flex-row gap-4 justify-center">
                            <Link
                                to="/patient/service-registration"
                                className="btn-primary"
                            >
                                <CreditCard className="h-4 w-4 mr-2" />
                                Thử lại thanh toán
                            </Link>
                            <Link
                                to="/patient/dashboard"
                                className="btn-secondary"
                            >
                                Về trang chủ
                            </Link>
                        </div>
                    </motion.div>
                </div>
            </div>
        </Layout>
    )
}

export default PaymentCancel

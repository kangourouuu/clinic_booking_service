import { motion } from 'framer-motion'
import { Shield, Clock, Users, Award } from 'lucide-react'
import { Card, CardContent } from '../../../components/ui/Card'

const features = [
    {
        icon: Shield,
        title: 'An toàn & Tin cậy',
        description: 'Đội ngũ bác sĩ giàu kinh nghiệm với hơn 10 năm hoạt động',
        color: 'text-success-600',
        bgColor: 'bg-success-50'
    },
    {
        icon: Clock,
        title: 'Phục vụ 24/7',
        description: 'Sẵn sàng phục vụ bạn mọi lúc, mọi nơi với dịch vụ cấp cứu',
        color: 'text-teal-600',
        bgColor: 'bg-teal-50'
    },
    {
        icon: Users,
        title: 'Đội ngũ chuyên nghiệp',
        description: 'Hơn 50 bác sĩ chuyên khoa với trình độ cao và tâm huyết',
        color: 'text-teal-600',
        bgColor: 'bg-teal-50'
    },
    {
        icon: Award,
        title: 'Công nghệ hiện đại',
        description: 'Trang thiết bị y tế tiên tiến nhập khẩu từ châu Âu',
        color: 'text-warning-600',
        bgColor: 'bg-warning-50'
    }
]

const HomeFeatures = () => (
    <section className="py-section bg-white">
        <div className="page-container">
            <div className="text-center space-y-4 mb-16">
                <h2 className="text-4xl font-bold text-gray-900 font-medical">
                    Tại sao chọn MediCare?
                </h2>
                <p className="text-xl text-gray-600 max-w-3xl mx-auto">
                    Chúng tôi cam kết mang đến trải nghiệm chăm sóc sức khỏe tốt nhất
                    với những ưu điểm vượt trội
                </p>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-8">
                {features.map((feature, index) => (
                    <motion.div
                        key={index}
                        initial={{ opacity: 0, y: 30 }}
                        whileInView={{ opacity: 1, y: 0 }}
                        transition={{ duration: 0.6, delay: index * 0.1 }}
                        viewport={{ once: true }}
                        className="h-full"
                    >
                        <Card className="h-full border-gray-200/80 hover:border-primary-300/50 hover:shadow-elevation-2 transition-colors duration-base group">
                            <CardContent className="p-8 text-center space-y-4">
                                <div className={`inline-flex p-4 rounded-full ${feature.bgColor} group-group-hover:bg-primary-100 transition-colors duration-base`}>
                                    <feature.icon className={`h-8 w-8 ${feature.color} group-hover:text-primary-600 transition-colors duration-base`} />
                                </div>
                                <h3 className="text-xl font-semibold text-gray-900">
                                    {feature.title}
                                </h3>
                                <p className="text-gray-600 leading-relaxed">
                                    {feature.description}
                                </p>
                            </CardContent>
                        </Card>
                    </motion.div>
                ))}
            </div>
        </div>
    </section>
)

export default HomeFeatures

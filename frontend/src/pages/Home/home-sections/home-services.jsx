import { motion } from 'framer-motion'
import { Link } from 'react-router-dom'
import { Stethoscope, Activity, ChevronRight, FlaskConical, Microscope } from 'lucide-react'
import Button from '../../../components/ui/Button'
import { Card, CardContent } from '../../../components/ui/Card'

const services = [
    {
        title: 'Khám tổng quát',
        description: 'Kiểm tra sức khỏe định kỳ và tầm soát bệnh sớm',
        image: 'https://images.unsplash.com/photo-1576091160550-2173dba999ef?ixlib=rb-4.0.3&auto=format&fit=crop&w=500&q=80',
        link: '/services/general',
        icon: Stethoscope
    },
    {
        title: 'Khám chuyên khoa',
        description: 'Tim mạch, Tiêu hóa, Thần kinh, Da liễu...',
        image: 'https://images.unsplash.com/photo-1612531386530-97286d97c2d2?ixlib=rb-4.0.3&auto=format&fit=crop&w=500&q=80',
        link: '/services/specialist',
        icon: Activity
    },
    {
        title: 'Xét nghiệm',
        description: 'Xét nghiệm máu, nước tiểu, vi sinh với kết quả nhanh',
        image: 'https://images.unsplash.com/photo-1581091226825-a6a2a5aee158?ixlib=rb-4.0.3&auto=format&fit=crop&w=500&q=80',
        link: '/services/lab',
        icon: FlaskConical
    },
    {
        title: 'Chẩn đoán hình ảnh',
        description: 'X-quang, CT, MRI, Siêu âm chất lượng cao',
        image: 'https://images.unsplash.com/photo-1579154286993-4093d15435e7?ixlib=rb-4.0.3&auto=format&fit=crop&w=500&q=80',
        link: '/services/imaging',
        icon: Microscope
    }
]

const HomeServices = () => (
    <section className="py-section bg-gray-50">
        <div className="page-container">
            <div className="text-center space-y-4 mb-16">
                <h2 className="text-4xl font-bold text-gray-900 font-medical">
                    Dịch vụ y tế
                </h2>
                <p className="text-xl text-gray-600 max-w-3xl mx-auto">
                    Đa dạng dịch vụ y tế chất lượng cao, đáp ứng mọi nhu cầu chăm sóc sức khỏe của bạn
                </p>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-8">
                {services.map((service, index) => {
                    const Icon = service.icon;
                    return (
                        <motion.div
                            key={index}
                            initial={{ opacity: 0, y: 30 }}
                            whileInView={{ opacity: 1, y: 0 }}
                            transition={{ duration: 0.6, delay: index * 0.1 }}
                            viewport={{ once: true }}
                        >
                            <Card className="overflow-hidden h-full flex flex-col group border-gray-200/80 hover:shadow-elevation-2 transition-colors duration-base">
                                <div className="relative overflow-hidden">
                                    <img
                                        src={service.image}
                                        alt={service.title}
                                        className="w-full h-48 object-cover group-transition- duration-base"
                                    />
                                    <div className="absolute inset-0 bg-gradient-to-t from-black/60 via-black/20 to-transparent"></div>
                                    <div className="absolute top-4 right-4 bg-white/90 backdrop-blur-sm p-2 rounded-full">
                                        <Icon className="h-6 w-6 text-primary-600" />
                                    </div>
                                </div>
                                <CardContent className="p-6 flex flex-col flex-grow">
                                    <h3 className="text-xl font-semibold text-gray-900 mb-2">
                                        {service.title}
                                    </h3>
                                    <p className="text-gray-600 mb-4 flex-grow">
                                        {service.description}
                                    </p>
                                    <Link
                                        to={service.link}
                                        className="inline-flex min-h-touch items-center font-medium text-primary-700 hover:underline"
                                    >
                                        Tìm hiểu thêm
                                        <ChevronRight className="h-4 w-4 ml-1" />
                                    </Link>
                                </CardContent>
                            </Card>
                        </motion.div>
                    )
                })}
            </div>

            <div className="text-center mt-16">
                <Button size="lg" className="text-lg px-8 py-4">
                    Xem tất cả dịch vụ
                    <ChevronRight className="h-5 w-5 ml-2" />
                </Button>
            </div>
        </div>
    </section>
)

export default HomeServices

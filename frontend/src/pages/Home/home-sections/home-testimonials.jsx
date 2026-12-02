import { motion } from 'framer-motion'
import { Star, Quote } from 'lucide-react'
import { Card, CardContent } from '../../../components/ui/Card'

const testimonials = [
    {
        name: 'Nguyễn Văn A',
        role: 'Khách hàng',
        content: 'Dịch vụ tuyệt vời, bác sĩ tận tâm và chu đáo. Tôi rất hài lòng với kết quả khám chữa bệnh.',
        rating: 5
    },
    {
        name: 'Trần Thị B',
        role: 'Khách hàng',
        content: 'Phòng khám hiện đại, sạch sẽ. Quy trình khám nhanh gọn, không phải chờ đợi lâu.',
        rating: 5
    }
]

const HomeTestimonials = () => (
    <section className="py-section bg-white">
        <div className="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8">
            <div className="text-center space-y-4 mb-16">
                <h2 className="text-4xl font-bold text-gray-900 font-medical">
                    Khách hàng nói gì về chúng tôi
                </h2>
                <p className="text-xl text-gray-600 max-w-3xl mx-auto">
                    Những phản hồi chân thực từ khách hàng đã tin tưởng sử dụng dịch vụ của chúng tôi
                </p>
            </div>

            <div className="space-y-12">
                {testimonials.map((testimonial, index) => (
                    <motion.div
                        key={index}
                        initial={{ opacity: 0, y: 30 }}
                        whileInView={{ opacity: 1, y: 0 }}
                        transition={{ duration: 0.6, delay: index * 0.2 }}
                        viewport={{ once: true }}
                    >
                        <Card className="border-gray-200/80 shadow-elevation-2">
                            <CardContent className="p-8 relative">
                                <Quote className="absolute top-6 left-6 h-12 w-12 text-gray-100" />
                                <div className="relative z-10">
                                    <div className="flex items-center space-x-1 mb-4">
                                        {[...Array(testimonial.rating)].map((_, i) => (
                                            <Star key={i} className="h-5 w-5 text-warning-400 fill-current" />
                                        ))}
                                    </div>
                                    <blockquote className="text-gray-700 text-lg leading-relaxed mb-6">
                                        "{testimonial.content}"
                                    </blockquote>
                                    <div className="flex items-center space-x-3">
                                        <div className="w-12 h-12 bg-primary-100 rounded-full flex items-center justify-center">
                                            <span className="text-primary-600 font-semibold">
                                                {testimonial.name.charAt(0)}
                                            </span>
                                        </div>
                                        <div>
                                            <div className="font-semibold text-gray-900">{testimonial.name}</div>
                                            <div className="text-gray-600 text-sm">{testimonial.role}</div>
                                        </div>
                                    </div>
                                </div>
                            </CardContent>
                        </Card>
                    </motion.div>
                ))}
            </div>
        </div>
    </section>
)

export default HomeTestimonials

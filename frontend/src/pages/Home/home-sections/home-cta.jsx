import { motion } from 'framer-motion'
import { Phone, Calendar } from 'lucide-react'
import Button from '../../../components/ui/Button'


const HomeCta = () => (
    <section className="relative py-section bg-brand overflow-hidden">
        
        <div className="relative page-container text-center">
            <motion.div
                initial={{ opacity: 0, y: 30 }}
                whileInView={{ opacity: 1, y: 0 }}
                transition={{ duration: 0.8 }}
                viewport={{ once: true }}
                className="space-y-8"
            >
                <div className="space-y-4">
                    <h2 className="text-4xl font-bold text-white font-medical">
                        Sẵn sàng chăm sóc sức khỏe của bạn?
                    </h2>
                    <p className="text-xl text-primary-100 max-w-3xl mx-auto">
                        Đặt lịch khám ngay hôm nay để được tư vấn và chăm sóc bởi đội ngũ y tế chuyên nghiệp
                    </p>
                </div>

                <div className="flex flex-col sm:flex-row gap-4 justify-center">
                    <motion.div whileHover={{ scale: 1.05 }} whileTap={{ scale: 0.95 }}>
                        <Button variant="secondary" size="xl" className="text-lg px-8 py-4 bg-white/90 hover:bg-white text-primary-600 shadow-elevation-2">
                            <Calendar className="h-5 w-5 mr-2" />
                            Đặt lịch khám
                        </Button>
                    </motion.div>
                    <motion.div whileHover={{ scale: 1.05 }} whileTap={{ scale: 0.95 }}>
                        <Button variant="outline" size="xl" className="text-lg px-8 py-4 border-white/50 text-white hover:bg-white hover:text-primary-600">
                            <Phone className="h-5 w-5 mr-2" />
                            Gọi ngay: 1900 1234
                        </Button>
                    </motion.div>
                </div>
            </motion.div>
        </div>
    </section>
)

export default HomeCta

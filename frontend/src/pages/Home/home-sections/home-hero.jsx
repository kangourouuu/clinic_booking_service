import { Link } from 'react-router-dom'
import { motion } from 'framer-motion'
import { Phone, Calendar, Activity, CheckCircle } from 'lucide-react'

const stats = [
    { number: '10+', label: 'Năm kinh nghiệm' },
    { number: '50+', label: 'Bác sĩ chuyên khoa' },
    { number: '10k+', label: 'Bệnh nhân tin tưởng' },
    { number: '24/7', label: 'Phục vụ không ngừng' }
]

const FloatingStat = ({ icon: Icon, tone, value, label, position, delay }) => (
    <motion.div
        initial={{ opacity: 0, y: 16 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5, delay }}
        className={`absolute ${position} flex items-center gap-3 rounded-lg border border-line bg-surface p-3 shadow-elevation-2`}
    >
        <span className={`rounded-md p-2 ${tone}`}><Icon className="h-6 w-6" aria-hidden="true" /></span>
        <span>
            <span className="block font-semibold text-ink">{value}</span>
            <span className="block text-sm text-ink-muted">{label}</span>
        </span>
    </motion.div>
)

const HomeHero = () => (
    <section className="bg-medical-hero">
        <div className="page-container py-section lg:py-section">
            <div className="grid grid-cols-1 items-center gap-12 lg:grid-cols-2">
                <motion.div
                    initial={{ opacity: 0, y: 16 }}
                    animate={{ opacity: 1, y: 0 }}
                    transition={{ duration: 0.5 }}
                    className="space-y-8 text-center lg:text-left"
                >
                    <div className="space-y-4">
                        <h1 className="text-4xl font-bold md:text-5xl lg:text-6xl">
                            Chăm sóc <span className="text-primary-700">sức khỏe</span> toàn diện
                        </h1>
                        <p className="mx-auto max-w-2xl text-lg text-ink-muted lg:mx-0">
                            Với đội ngũ bác sĩ giàu kinh nghiệm và trang thiết bị y tế hiện đại,
                            chúng tôi cam kết mang đến dịch vụ chăm sóc sức khỏe tốt nhất cho bạn và gia đình.
                        </p>
                    </div>

                    <div className="flex flex-col justify-center gap-3 sm:flex-row lg:justify-start">
                        <Link to="/patient/booking/new" className="btn-primary px-8 py-3 text-base">
                            <Calendar className="h-5 w-5" aria-hidden="true" />
                            Đặt lịch khám
                        </Link>
                        <a href="tel:19001234" className="btn-secondary px-8 py-3 text-base">
                            <Phone className="h-5 w-5" aria-hidden="true" />
                            Hotline: 1900 1234
                        </a>
                    </div>

                    <dl className="grid grid-cols-2 gap-4 pt-4 lg:grid-cols-4">
                        {stats.map((stat) => (
                            <div key={stat.label} className="text-center">
                                <dt className="sr-only">{stat.label}</dt>
                                <dd className="text-3xl font-bold text-primary-700 lg:text-4xl">{stat.number}</dd>
                                <dd className="mt-1 text-sm text-ink-muted">{stat.label}</dd>
                            </div>
                        ))}
                    </dl>
                </motion.div>

                <motion.div
                    initial={{ opacity: 0, scale: 0.96 }}
                    animate={{ opacity: 1, scale: 1 }}
                    transition={{ duration: 0.5, delay: 0.1 }}
                    className="relative mx-auto w-full max-w-xl pb-8"
                >
                    <img
                        src="https://images.unsplash.com/photo-1576091160550-2173dba999ef?ixlib=rb-4.0.3&auto=format&fit=crop&w=800&q=80"
                        alt="Medical professionals"
                        width="800"
                        height="533"
                        className="aspect-[3/2] w-full rounded-lg object-cover shadow-elevation-2"
                    />
                    <FloatingStat icon={CheckCircle} tone="bg-success-100 text-success-700" value="99.9%" label="Hài lòng" position="left-3 top-3" delay={0.4} />
                    <FloatingStat icon={Activity} tone="bg-primary-100 text-primary-700" value="24/7" label="Hỗ trợ" position="bottom-0 right-3" delay={0.5} />
                </motion.div>
            </div>
        </div>
    </section>
)

export default HomeHero

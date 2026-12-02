import Layout from '../../components/layout/Layout'
import HomeHero from './home-sections/home-hero'
import HomeFeatures from './home-sections/home-features'
import HomeServices from './home-sections/home-services'
import HomeTestimonials from './home-sections/home-testimonials'
import HomeCta from './home-sections/home-cta'

const HomePage = () => (
    <Layout>
        <HomeHero />
        <HomeFeatures />
        <HomeServices />
        <HomeTestimonials />
        <HomeCta />
    </Layout>
)

export default HomePage

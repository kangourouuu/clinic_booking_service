import { useState } from 'react'
import { Users, Stethoscope, User, ClipboardList, LayoutDashboard, TrendingUp } from 'lucide-react'
import PatientManagement from './PatientManagement'
import DoctorManagement from './DoctorManagement'
import NurseManagement from './NurseManagement'
import ServiceManagement from './ServiceManagement'
import AnalyticsDashboard from './AnalyticsDashboard'
import { cn } from '../../utils/helpers'

const tabs = [
    { id: 'analytics', label: 'Thống kê & Doanh thu', icon: TrendingUp, Component: AnalyticsDashboard },
    { id: 'patients', label: 'Quản lý Bệnh nhân', icon: Users, Component: PatientManagement },
    { id: 'doctors', label: 'Quản lý Bác sĩ', icon: Stethoscope, Component: DoctorManagement },
    { id: 'nurses', label: 'Quản lý Y tá', icon: User, Component: NurseManagement },
    { id: 'services', label: 'Quản lý Dịch vụ', icon: ClipboardList, Component: ServiceManagement },
]

const AdminDashboardPage = () => {
    const [activeTab, setActiveTab] = useState('analytics')
    const { Component: ActivePanel } = tabs.find((tab) => tab.id === activeTab)

    return (
        <div className="flex min-h-screen flex-col bg-canvas lg:flex-row">
            <aside className="shrink-0 border-b border-line bg-surface lg:w-64 lg:border-b-0 lg:border-r">
                <div className="flex items-center gap-3 border-b border-line p-4 lg:p-6">
                    <span className="rounded-lg bg-brand p-2 text-on-brand">
                        <LayoutDashboard className="h-6 w-6" aria-hidden="true" />
                    </span>
                    <span className="font-display text-xl font-bold">Admin Panel</span>
                </div>
                <div role="tablist" aria-label="Quản trị" aria-orientation="vertical" className="flex overflow-x-auto lg:mt-4 lg:flex-col lg:overflow-visible">
                    {tabs.map(({ id, label, icon: Icon }) => (
                        <button
                            key={id}
                            id={`admin-tab-${id}`}
                            role="tab"
                            type="button"
                            aria-selected={activeTab === id}
                            aria-controls="admin-panel"
                            onClick={() => setActiveTab(id)}
                            className={cn(
                                'flex min-h-touch shrink-0 items-center gap-3 whitespace-nowrap border-b-4 px-4 text-sm font-medium transition-colors duration-base lg:border-b-0 lg:border-r-4 lg:px-6',
                                activeTab === id
                                    ? 'border-brand bg-primary-50 text-primary-700'
                                    : 'border-transparent text-gray-700 hover:bg-gray-100'
                            )}
                        >
                            <Icon className="h-5 w-5" aria-hidden="true" />
                            {label}
                        </button>
                    ))}
                </div>
            </aside>

            <main id="admin-panel" role="tabpanel" aria-labelledby={`admin-tab-${activeTab}`} className="min-w-0 flex-1 p-4 sm:p-8 lg:p-10">
                <ActivePanel />
            </main>
        </div>
    )
}

export default AdminDashboardPage

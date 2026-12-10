import { Stethoscope } from 'lucide-react'
import { doctorWorkload } from './analytics-sample-data'

const headers = ['Bác sĩ', 'Chuyên khoa', 'Bệnh nhân hôm nay', 'Đánh giá', 'Trạng thái']

const DoctorWorkloadTable = () => (
    <section className="card">
        <div className="mb-4 border-b border-line pb-4">
            <h3 className="flex items-center gap-2 text-base font-bold">
                <Stethoscope className="h-5 w-5 text-primary-700" aria-hidden="true" />
                Hiệu Suất & Công Suất Khám Của Bác Sĩ
            </h3>
            <p className="text-xs text-ink-muted">Theo dõi số lượt khám và đánh giá của bệnh nhân</p>
        </div>
        <div className="overflow-x-auto">
            <table className="w-full min-w-[40rem] text-left text-sm text-gray-700">
                <thead className="bg-gray-100 text-xs font-bold uppercase tracking-wider text-gray-700">
                    <tr>{headers.map((header) => <th key={header} scope="col" className="px-4 py-3">{header}</th>)}</tr>
                </thead>
                <tbody className="divide-y divide-line">
                    {doctorWorkload.map((doctor) => (
                        <tr key={doctor.name} className="hover:bg-gray-50">
                            <td className="px-4 py-3.5 font-bold text-ink">
                                <span className="flex items-center gap-2.5">
                                    <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-primary-100 text-xs font-bold text-primary-800" aria-hidden="true">
                                        {doctor.name.split(' ').slice(-1)[0][0]}
                                    </span>
                                    {doctor.name}
                                </span>
                            </td>
                            <td className="px-4 py-3.5">{doctor.specialty}</td>
                            <td className="px-4 py-3.5 font-mono font-bold text-primary-700">{doctor.patients} lượt</td>
                            <td className="px-4 py-3.5 font-bold text-warning-800">{doctor.rating}</td>
                            <td className="px-4 py-3.5">
                                <span className={`inline-flex rounded-full px-2.5 py-1 text-xs font-bold ${
                                    doctor.status === 'Đang trực'
                                        ? 'border border-success-200 bg-success-100 text-success-800'
                                        : 'bg-gray-100 text-gray-700'
                                }`}>
                                    {doctor.status}
                                </span>
                            </td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    </section>
)

export default DoctorWorkloadTable

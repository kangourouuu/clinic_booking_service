import { Stethoscope } from 'lucide-react'
import { DOCTORS } from './booking-options'

const DoctorPicker = ({ selectedDoctor, onSelect }) => (
    <div role="radiogroup" aria-labelledby="doctor-picker-title" className="card">
        <h2 id="doctor-picker-title" className="mb-3 flex items-center gap-2 text-base font-semibold">
            <Stethoscope className="h-5 w-5 text-primary-700" aria-hidden="true" />
            1. Chọn Bác sĩ phụ trách
        </h2>
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
            {DOCTORS.map((doctor) => {
                const isSelected = selectedDoctor?.id === doctor.id
                return (
                    <label
                        key={doctor.id}
                        className={`cursor-pointer rounded-lg border-2 p-4 transition-colors has-[:focus-visible]:outline has-[:focus-visible]:outline-[3px] has-[:focus-visible]:outline-focus ${
                            isSelected ? 'border-brand bg-primary-50' : 'border-line bg-surface hover:border-primary-300'
                        }`}
                    >
                        <input
                            type="radio"
                            name="doctor"
                            value={doctor.id}
                            checked={isSelected}
                            onChange={() => onSelect(doctor)}
                            className="sr-only"
                        />
                        <span className="mb-3 flex h-10 w-10 items-center justify-center rounded-full bg-primary-100 font-bold text-primary-700" aria-hidden="true">
                            {doctor.name.split(' ').slice(-1)[0][0]}
                        </span>
                        <span className="block text-sm font-bold leading-tight text-ink">{doctor.name}</span>
                        <span className="mt-1 block text-xs font-medium text-primary-700">{doctor.specialty}</span>
                        <span className="mt-2 flex items-center justify-between border-t border-line pt-2 text-xs text-ink-muted">
                            <span>{doctor.room}</span>
                            <span className="font-semibold text-success-700">Sẵn sàng</span>
                        </span>
                    </label>
                )
            })}
        </div>
    </div>
)

export default DoctorPicker

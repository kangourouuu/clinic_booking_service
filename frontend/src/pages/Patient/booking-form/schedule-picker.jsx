import { Calendar as CalendarIcon } from 'lucide-react'
import { Input, Textarea } from '../../../components/ui/Input'
import { TIME_SLOTS } from './booking-options'

const SchedulePicker = ({ selectedDate, onDateChange, selectedTimeSlot, onTimeSlotChange }) => (
    <section aria-labelledby="schedule-picker-title" className="card space-y-4">
        <h2 id="schedule-picker-title" className="flex items-center gap-2 text-base font-semibold">
            <CalendarIcon className="h-5 w-5 text-primary-700" aria-hidden="true" />
            2. Chọn Ngày & Khung giờ khám
        </h2>
        <Input
            label="Ngày hẹn khám"
            type="date"
            value={selectedDate}
            min={new Date().toISOString().split('T')[0]}
            onChange={(event) => onDateChange(event.target.value)}
            className="sm:w-64"
        />
        <div role="radiogroup" aria-label="Khung giờ khám còn trống (30 phút / lượt)">
            <p className="mb-2 text-sm font-medium text-gray-700">Khung giờ khám còn trống (30 phút / lượt)</p>
            <div className="grid grid-cols-3 gap-2 sm:grid-cols-5 md:grid-cols-7">
                {TIME_SLOTS.map((slot) => {
                    const isSelected = selectedTimeSlot === slot.id
                    return (
                        <button
                            key={slot.id}
                            type="button"
                            role="radio"
                            aria-checked={isSelected}
                            onClick={() => onTimeSlotChange(slot.id)}
                            className={`min-h-touch rounded-md border text-sm font-semibold transition-colors ${
                                isSelected
                                    ? 'border-brand bg-brand text-on-brand'
                                    : 'border-line bg-surface text-gray-700 hover:border-primary-300 hover:bg-gray-50'
                            }`}
                        >
                            {slot.id}
                        </button>
                    )
                })}
            </div>
        </div>
    </section>
)

export const NotesField = ({ notes, onChange }) => (
    <div className="card">
        <Textarea
            label="3. Lý do khám hoặc triệu chứng (không bắt buộc)"
            rows={3}
            value={notes}
            onChange={(event) => onChange(event.target.value)}
            placeholder="Mô tả triệu chứng hoặc lý do khám để bác sĩ chuẩn bị tốt hơn..."
        />
    </div>
)

export default SchedulePicker

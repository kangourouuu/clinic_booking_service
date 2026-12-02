import { getBookingStatus } from './booking-status'

export const StatusIcon = ({ status, className }) => {
    const { Icon, spin } = getBookingStatus(status)
    return <Icon className={`${className} ${spin ? 'animate-spin motion-reduce:animate-none' : ''}`} aria-hidden="true" />
}

export default StatusIcon

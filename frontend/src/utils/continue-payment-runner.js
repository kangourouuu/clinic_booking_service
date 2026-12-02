import { continueExpiredBookingPayment, isConflictError } from './continue-payment.js'

export const createContinuePaymentRunner = () => {
    let inFlight = false

    return {
        isInFlight: () => inFlight,
        reset: () => {
            inFlight = false
        },
        run: async ({
            booking,
            user,
            reopenBooking,
            createCheckout,
            redirect,
            refreshBookings,
            onStart,
            onError,
            onSettled,
        }) => {
            if (inFlight) {
                return null
            }

            inFlight = true
            if (onStart) {
                onStart(booking?.queue_id ?? null)
            }

            let redirected = false
            try {
                const url = await continueExpiredBookingPayment({
                    booking,
                    user,
                    reopenBooking,
                    createCheckout,
                    redirect,
                })
                redirected = true
                return url
            } catch (err) {
                const message = err.message || 'Unable to continue payment. Please try again.'
                if (onError) {
                    onError({
                        error: err,
                        message,
                        showBookAgain: isConflictError(err) && !err.reopened,
                    })
                }
                if ((err.reopened || isConflictError(err)) && refreshBookings) {
                    try {
                        await refreshBookings()
                    } catch {
                        return null
                    }
                }
                return null
            } finally {
                if (!redirected) {
                    inFlight = false
                    if (onSettled) {
                        onSettled()
                    }
                }
            }
        },
    }
}

import test from 'node:test'
import assert from 'node:assert/strict'
import {
    CONFLICT_MESSAGE,
    PAYMENT_WINDOW_CLOSED_MESSAGE,
    canContinuePayment,
    continueExpiredBookingPayment,
} from './continue-payment.js'

const makeHttpError = (status, errorText) => {
    const err = new Error(errorText || `HTTP ${status}`)
    err.response = { status, data: errorText ? { error: errorText } : {} }
    return err
}

test('continue payment eligibility allows only expired bookings with positive integer queue_id', () => {
    assert.equal(canContinuePayment({ queue_id: 42, booking_status: 'expired' }), true)
    assert.equal(canContinuePayment({ queue_id: '42', booking_status: 'expired' }), true)
    for (const status of ['pending payment', 'waiting', 'in progress', 'completed', 'cancelled', 'created drug receipt', '']) {
        assert.equal(canContinuePayment({ queue_id: 42, booking_status: status }), false)
    }
    assert.equal(canContinuePayment(null), false)
    assert.equal(canContinuePayment(undefined), false)
    assert.equal(canContinuePayment({ booking_status: 'expired' }), false)
    assert.equal(canContinuePayment({ queue_id: 0, booking_status: 'expired' }), false)
    assert.equal(canContinuePayment({ queue_id: -1, booking_status: 'expired' }), false)
})

test('continueExpiredBookingPayment reopens booking, creates checkout with booking_queue_id, and redirects', async () => {
    const calls = []
    const booking = {
        queue_id: 77,
        patient_name: 'Nguyen Van A',
        patient_email: 'a@example.com',
        patient_phone_number: '0900000000',
        appointment: '2026-12-03T09:00:00+07:00',
        booking_status: 'expired',
    }
    const reopened = {
        queue_id: 77,
        service_id: 'aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee',
        booking_status: 'pending payment',
    }

    const url = await continueExpiredBookingPayment({
        booking,
        user: { id: 'user-1' },
        reopenBooking: async (id) => {
            calls.push(['reopen', id])
            return { status_code: 200, data: reopened }
        },
        createCheckout: async (payload) => {
            calls.push(['checkout', payload])
            return { status_code: 200, data: { checkout_url: 'https://checkout.stripe.com/pay/cs_test_123' } }
        },
        redirect: (target) => {
            calls.push(['redirect', target])
        },
    })

    assert.equal(url, 'https://checkout.stripe.com/pay/cs_test_123')
    assert.equal(calls.length, 3)
    assert.deepEqual(calls[0], ['reopen', 77])
    assert.deepEqual(calls[1], [
        'checkout',
        {
            booking_queue_id: 77,
            service_id: 'aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee',
            patient_name: 'Nguyen Van A',
            patient_email: 'a@example.com',
            patient_phone: '0900000000',
            appointment_date: '2026-12-03T09:00:00+07:00',
        },
    ])
    assert.equal('idempotency_key' in calls[1][1], false)
    assert.deepEqual(calls[2], ['redirect', 'https://checkout.stripe.com/pay/cs_test_123'])
})

test('continueExpiredBookingPayment rejects non-expired booking before calling APIs', async () => {
    let called = false
    await assert.rejects(
        () =>
            continueExpiredBookingPayment({
                booking: { queue_id: 10, booking_status: 'waiting' },
                reopenBooking: async () => { called = true },
                createCheckout: async () => { called = true },
                redirect: () => { called = true },
            }),
        (err) => err.reopened === false && err.status === 409
    )
    assert.equal(called, false)
})

test('continueExpiredBookingPayment surfaces 409 slot or status conflict clearly and skips checkout', async () => {
    let checkoutCalled = false
    let redirectCalled = false

    await assert.rejects(
        () =>
            continueExpiredBookingPayment({
                booking: { queue_id: 88, booking_status: 'expired' },
                reopenBooking: async () => { throw makeHttpError(409, 'slot conflict') },
                createCheckout: async () => { checkoutCalled = true },
                redirect: () => { redirectCalled = true },
            }),
        (err) => {
            assert.equal(err.status, 409)
            assert.equal(err.reopened, false)
            assert.equal(err.message, CONFLICT_MESSAGE)
            assert.match(err.message, /no longer available/i)
            assert.match(err.message, /book/i)
            return true
        }
    )

    assert.equal(checkoutCalled, false)
    assert.equal(redirectCalled, false)
})

test('continueExpiredBookingPayment handles 403 non-owner and 404 unknown booking without checkout', async () => {
    let checkoutCalled = false
    await assert.rejects(
        () =>
            continueExpiredBookingPayment({
                booking: { queue_id: 89, booking_status: 'expired' },
                reopenBooking: async () => {
                    throw makeHttpError(403, 'Booking does not belong to you.')
                },
                createCheckout: async () => {
                    checkoutCalled = true
                },
                redirect: () => {},
            }),
        (err) => err.status === 403 && err.reopened === false && err.message === 'Booking does not belong to you.'
    )

    await assert.rejects(
        () =>
            continueExpiredBookingPayment({
                booking: { queue_id: 90, booking_status: 'expired' },
                reopenBooking: async () => {
                    throw makeHttpError(404, 'Booking not found.')
                },
                createCheckout: async () => {
                    checkoutCalled = true
                },
                redirect: () => {},
            }),
        (err) => err.status === 404 && err.reopened === false && err.message === 'Booking not found.'
    )
    assert.equal(checkoutCalled, false)
})

test('continueExpiredBookingPayment marks reopened true and shows closed window copy when checkout fails with 409 or missing URL', async () => {
    let redirected = false
    await assert.rejects(
        () =>
            continueExpiredBookingPayment({
                booking: { queue_id: 91, booking_status: 'expired' },
                reopenBooking: async () => ({ data: { queue_id: 91 } }),
                createCheckout: async () => {
                    throw makeHttpError(409, 'Payment deadline has passed.')
                },
                redirect: () => {
                    redirected = true
                },
            }),
        (err) => {
            assert.equal(err.status, 409)
            assert.equal(err.reopened, true)
            assert.equal(err.message, PAYMENT_WINDOW_CLOSED_MESSAGE)
            assert.equal(err.message, 'Your payment window has closed. Please try again.')
            return true
        }
    )

    await assert.rejects(
        () =>
            continueExpiredBookingPayment({
                booking: { queue_id: 92, booking_status: 'expired' },
                reopenBooking: async () => ({ data: { queue_id: 92 } }),
                createCheckout: async () => ({ data: {} }),
                redirect: () => { redirected = true },
            }),
        (err) => err.reopened === true && /Checkout URL/i.test(err.message)
    )
    assert.equal(redirected, false)
})

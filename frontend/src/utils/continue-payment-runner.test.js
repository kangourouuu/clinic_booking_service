import test from 'node:test'
import assert from 'node:assert/strict'
import { CONFLICT_MESSAGE, PAYMENT_WINDOW_CLOSED_MESSAGE } from './continue-payment.js'
import { createContinuePaymentRunner } from './continue-payment-runner.js'

const makeHttpError = (status, errorText) => {
    const err = new Error(errorText || `HTTP ${status}`)
    err.response = {
        status,
        data: errorText ? { error: errorText } : {},
    }
    return err
}

test('continue payment runner ignores double-clicks while request is in flight and stays locked on redirect', async () => {
    const runner = createContinuePaymentRunner()
    let reopenCount = 0
    let checkoutCount = 0
    let releaseReopen
    const started = []
    let settledCount = 0
    const redirects = []

    const booking = { queue_id: 55, service_id: 'svc-1', booking_status: 'expired' }
    const params = {
        booking,
        user: { email: 'a@example.com' },
        reopenBooking: () => {
            reopenCount += 1
            return new Promise((resolve) => {
                releaseReopen = () => resolve({ data: { queue_id: 55, service_id: 'svc-1' } })
            })
        },
        createCheckout: async () => {
            checkoutCount += 1
            return { data: { checkout_url: 'https://checkout.stripe.com/pay/cs_single' } }
        },
        redirect: (url) => redirects.push(url),
        onStart: (id) => started.push(id),
        onSettled: () => {
            settledCount += 1
        },
    }

    const first = runner.run(params)
    assert.equal(runner.isInFlight(), true)

    const second = runner.run(params)
    assert.equal(await second, null)
    assert.equal(reopenCount, 1)
    assert.deepEqual(started, [55])

    releaseReopen()
    const url = await first
    assert.equal(url, 'https://checkout.stripe.com/pay/cs_single')
    assert.equal(checkoutCount, 1)
    assert.deepEqual(redirects, ['https://checkout.stripe.com/pay/cs_single'])
    assert.equal(runner.isInFlight(), true)
    assert.equal(settledCount, 0)

    runner.reset()
    assert.equal(runner.isInFlight(), false)
})

test('continue payment runner on checkout 409 after reopen shows payment window closed copy, refreshes history, and unlocks', async () => {
    const runner = createContinuePaymentRunner()
    let refreshCount = 0
    let settledCount = 0
    const errors = []

    const result = await runner.run({
        booking: { queue_id: 66, service_id: 'svc-2', booking_status: 'expired' },
        reopenBooking: async () => ({ data: { queue_id: 66, service_id: 'svc-2' } }),
        createCheckout: async () => {
            throw makeHttpError(409, 'deadline expired')
        },
        redirect: () => {
            assert.fail('redirect should not be called on checkout 409')
        },
        refreshBookings: async () => {
            refreshCount += 1
        },
        onError: (info) => errors.push(info),
        onSettled: () => {
            settledCount += 1
        },
    })

    assert.equal(result, null)
    assert.equal(refreshCount, 1)
    assert.equal(settledCount, 1)
    assert.equal(runner.isInFlight(), false)
    assert.equal(errors.length, 1)
    assert.equal(errors[0].message, PAYMENT_WINDOW_CLOSED_MESSAGE)
    assert.equal(errors[0].showBookAgain, false)
})

test('continue payment runner keeps reopen 409 conflict copy with book again and refreshes history', async () => {
    const runner = createContinuePaymentRunner()
    let refreshCount = 0
    const errors = []

    await runner.run({
        booking: { queue_id: 67, service_id: 'svc-2', booking_status: 'expired' },
        reopenBooking: async () => {
            throw makeHttpError(409, 'slot taken')
        },
        createCheckout: async () => {
            assert.fail('checkout should not be called on reopen 409')
        },
        redirect: () => {},
        refreshBookings: async () => {
            refreshCount += 1
        },
        onError: (info) => errors.push(info),
    })

    assert.equal(refreshCount, 1)
    assert.equal(runner.isInFlight(), false)
    assert.equal(errors[0].message, CONFLICT_MESSAGE)
    assert.equal(errors[0].showBookAgain, true)
})

test('continue payment runner unlocks without refreshing on 403/404 reopen errors', async () => {
    const runner = createContinuePaymentRunner()
    let refreshCount = 0
    const errors = []

    await runner.run({
        booking: { queue_id: 68, service_id: 'svc-2', booking_status: 'expired' },
        reopenBooking: async () => {
            throw makeHttpError(403, 'Booking does not belong to you.')
        },
        createCheckout: async () => {},
        redirect: () => {},
        refreshBookings: async () => {
            refreshCount += 1
        },
        onError: (info) => errors.push(info),
    })

    assert.equal(refreshCount, 0)
    assert.equal(runner.isInFlight(), false)
    assert.equal(errors[0].message, 'Booking does not belong to you.')
    assert.equal(errors[0].showBookAgain, false)
})

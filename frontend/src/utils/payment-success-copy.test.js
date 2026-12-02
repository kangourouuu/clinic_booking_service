import test from 'node:test'
import assert from 'node:assert/strict'
import {
    buildReopenCheckoutPayload,
    getBookingStatusMeta,
    normalizeBookingHistoryResponse,
} from './continue-payment.js'
import { PAYMENT_SUCCESS_COPY } from './payment-success-copy.js'

test('history response normalization handles microservice slice, legacy pagination, and empty boundaries', () => {
    assert.deepEqual(
        normalizeBookingHistoryResponse({
            status_code: 200,
            data: [{ queue_id: 1, booking_status: 'expired' }],
        }),
        {
            items: [{ queue_id: 1, booking_status: 'expired' }],
            total: 1,
        }
    )

    assert.deepEqual(
        normalizeBookingHistoryResponse({
            data: {
                Data: [{ queue_id: 2, booking_status: 'waiting' }],
                Pagination: { total: 15 },
            },
        }),
        {
            items: [{ queue_id: 2, booking_status: 'waiting' }],
            total: 15,
        }
    )

    assert.deepEqual(normalizeBookingHistoryResponse({ data: [] }), { items: [], total: 0 })
    assert.deepEqual(normalizeBookingHistoryResponse(null), { items: [], total: 0 })
    assert.deepEqual(normalizeBookingHistoryResponse({ data: null }), { items: [], total: 0 })
})

test('buildReopenCheckoutPayload falls back from reopened fields to booking then user without idempotency_key', () => {
    const payload = buildReopenCheckoutPayload(
        { queue_id: 5, service_id: 'svc-1', appointment: '2026-12-04T10:00:00+07:00' },
        { patient_name: 'Reopened Name' },
        { email: 'user@example.com', phone_number: '0911111111' }
    )
    assert.deepEqual(payload, {
        booking_queue_id: 5,
        service_id: 'svc-1',
        patient_name: 'Reopened Name',
        patient_email: 'user@example.com',
        patient_phone: '0911111111',
        appointment_date: '2026-12-04T10:00:00+07:00',
    })
    assert.equal('idempotency_key' in payload, false)
})

test('status meta handles known, unknown, and empty statuses', () => {
    assert.equal(getBookingStatusMeta('expired').label, 'Expired')
    assert.equal(getBookingStatusMeta('pending payment').label, 'Pending payment')
    assert.equal(getBookingStatusMeta('').label, 'Unknown')
    assert.equal(getBookingStatusMeta('custom').label, 'custom')
})

test('payment success copy states payment received and automatic refund without claiming booking confirmed', () => {
    assert.equal(
        PAYMENT_SUCCESS_COPY.subtitle,
        'Payment received. If your booking could not be confirmed, you will be refunded automatically.'
    )
    const allCopy = [
        PAYMENT_SUCCESS_COPY.title,
        PAYMENT_SUCCESS_COPY.subtitle,
        PAYMENT_SUCCESS_COPY.statusValue,
        ...PAYMENT_SUCCESS_COPY.nextSteps,
    ].join(' ')
    assert.doesNotMatch(
        allCopy,
        /your booking is confirmed|booking confirmed|đã được đăng ký thành công|đăng ký dịch vụ thành công/i
    )
})

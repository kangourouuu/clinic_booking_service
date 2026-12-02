import test from 'node:test'
import assert from 'node:assert/strict'
import { resolveTabTarget } from './focus-trap.js'

const [a, b, c] = ['a', 'b', 'c']
const list = [a, b, c]

test('Tab on last element wraps to first', () => {
    assert.equal(resolveTabTarget(list, c, false), a)
})

test('Shift+Tab on first element wraps to last', () => {
    assert.equal(resolveTabTarget(list, a, true), c)
})

test('Tab in the middle is left to the browser', () => {
    assert.equal(resolveTabTarget(list, b, false), null)
    assert.equal(resolveTabTarget(list, b, true), null)
})

test('focus outside the panel is pulled back in', () => {
    assert.equal(resolveTabTarget(list, 'outside', false), a)
    assert.equal(resolveTabTarget(list, 'outside', true), c)
})

test('panel without focusables yields no target', () => {
    assert.equal(resolveTabTarget([], null, false), null)
})

test('single focusable wraps onto itself', () => {
    assert.equal(resolveTabTarget([a], a, false), a)
    assert.equal(resolveTabTarget([a], a, true), a)
})

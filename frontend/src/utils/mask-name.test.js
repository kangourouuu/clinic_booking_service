import test from 'node:test'
import assert from 'node:assert/strict'
import { maskName } from '../pages/Home/queue-board/queue-board-format.js'

test('masks given names after the first word', () => {
    assert.equal(maskName('Nguyen Van An'), 'Nguyen V*** A***')
})

test('double spaces never yield undefined', () => {
    assert.equal(maskName('Nguyen  Van'), 'Nguyen V***')
    assert.ok(!maskName('A   B  C').includes('undefined'))
})

test('surrounding whitespace is ignored', () => {
    assert.equal(maskName('  Tran   Binh '), 'Tran B***')
})

test('single word is returned as is', () => {
    assert.equal(maskName('An'), 'An')
})

test('missing or blank name falls back to generic label', () => {
    assert.equal(maskName(''), 'Bệnh nhân')
    assert.equal(maskName(null), 'Bệnh nhân')
    assert.equal(maskName('   '), 'Bệnh nhân')
})

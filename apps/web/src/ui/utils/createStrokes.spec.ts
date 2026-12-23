import { describe, expect, it, vi } from 'vitest'

import { createStrokes } from './createStrokes'

const drawPath = vi.hoisted(() => vi.fn())

vi.mock('roughjs', () => ({ default: { generator: () => ({ path: drawPath }) } }))

describe('createStrokes', () => {
	it('returns no strokes for an empty path', () => {
		expect(createStrokes('')).toEqual([])
		expect(drawPath).not.toHaveBeenCalled()
	})

	it('joins connected sides into one stroke', () => {
		const ops = [
			{ op: 'move', data: [0, 0] },
			{ op: 'bcurveTo', data: [30, 1, 60, 1, 100, 0] },
			{ op: 'move', data: [100, 0] },
			{ op: 'bcurveTo', data: [101, 20, 101, 30, 100, 50] },
		]
		drawPath.mockReturnValueOnce({ sets: [{ ops }] })

		expect(createStrokes('corner')).toEqual(['M0 0C30 1 60 1 100 0C101 20 101 30 100 50'])
	})

	it('starts a new stroke when the pencil is lifted', () => {
		const ops = [
			{ op: 'move', data: [0, 0] },
			{ op: 'bcurveTo', data: [30, 1, 60, 1, 100, 0] },
			{ op: 'move', data: [0, 20] },
			{ op: 'bcurveTo', data: [30, 21, 60, 21, 100, 20] },
		]
		drawPath.mockReturnValueOnce({ sets: [{ ops }] })

		expect(createStrokes('two lines')).toEqual(['M0 0C30 1 60 1 100 0', 'M0 20C30 21 60 21 100 20'])
	})

	it('rounds the points to keep the markup short', () => {
		const ops = [
			{ op: 'move', data: [0.123456, 0] },
			{ op: 'bcurveTo', data: [30.987654, 1, 60, 1, 100, 0] },
		]
		drawPath.mockReturnValueOnce({ sets: [{ ops }] })

		expect(createStrokes('long numbers')).toEqual(['M0.12 0C30.99 1 60 1 100 0'])
	})

	it('sketches the same path only once', () => {
		drawPath.mockReturnValue({ sets: [{ ops: [] }] })

		createStrokes('same path')
		createStrokes('same path')

		expect(drawPath).toHaveBeenCalledOnce()
	})
})

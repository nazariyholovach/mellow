import { describe, expect, it } from 'vitest'

import { createArrowPath } from './createArrowPath'

describe('createArrowPath', () => {
	it('stops before both nodes', () => {
		const { line } = createArrowPath({ x: 0, y: 0 }, { x: 352, y: 0 })

		expect(line).toMatch(/^M88 0Q/)
		expect(line).toMatch(/ 264 0$/)
	})

	it('ends the head at the end of the line', () => {
		const { head } = createArrowPath({ x: 0, y: 0 }, { x: 352, y: 0 })

		expect(head).toContain('L264 0L')
	})

	it('still points forward when the nodes are close', () => {
		const { line } = createArrowPath({ x: 0, y: 0 }, { x: 100, y: 0 })

		expect(line).toMatch(/^M45 0Q/)
		expect(line).toMatch(/ 55 0$/)
	})

	it('stays valid when both nodes are at the same point', () => {
		const { line, head, label } = createArrowPath({ x: 100, y: 100 }, { x: 100, y: 100 })

		expect(line + head).not.toContain('NaN')
		expect(label).toEqual({ x: 100, y: 100, anchor: 'middle' })
	})

	it.each([
		['above a line going right', { x: 400, y: 0 }, 'middle'],
		['right of a line going down', { x: 0, y: 400 }, 'start'],
		['left of a line going up', { x: 0, y: -400 }, 'end'],
	])('puts the label %s', (_, to, anchor) => {
		const { label } = createArrowPath({ x: 0, y: 0 }, to)

		expect(label.anchor).toBe(anchor)
	})
})

import { describe, expect, it, vi } from 'vitest'

import { createSketch } from './createSketch'

describe('createSketch', () => {
	it('returns the drawn content as an svg url of the given size', () => {
		const sketch = createSketch('content', 100, 6, () => '<path d="M0 0"/>')

		const svg = decodeURIComponent(sketch)
		expect(svg).toMatch(/^url\("data:image\/svg\+xml,<svg /)
		expect(svg).toContain('width="100" height="6"')
		expect(svg).toContain('<path d="M0 0"/>')
	})

	it('reuses the sketch for the same key and size', () => {
		const drawContent = vi.fn(() => '<path/>')
		const first = createSketch('same', 100, 6, drawContent)

		const second = createSketch('same', 100, 6, drawContent)

		expect(second).toBe(first)
		expect(drawContent).toHaveBeenCalledOnce()
	})

	it.each([
		['key', 'other', 100, 6],
		['width', 'original', 200, 6],
		['height', 'original', 100, 9],
	])('draws a new sketch for a different %s', (_, key, width, height) => {
		const drawContent = vi.fn(() => '<path/>')
		createSketch('original', 100, 6, () => '<path/>')

		createSketch(key, width, height, drawContent)

		expect(drawContent).toHaveBeenCalledOnce()
	})
})

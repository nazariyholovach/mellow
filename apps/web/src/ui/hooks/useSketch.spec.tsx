import { act, type ReactElement } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { useSketch } from './useSketch'

vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true)

const [observer] = vi.mocked(ResizeObserver).mock.instances
const [[notify]] = vi.mocked(ResizeObserver).mock.calls

const drawSketch = vi.fn((_node: HTMLElement, width: number, height: number) => `url("${width}x${height}")`)

function Sketch(): ReactElement {
	return <div ref={useSketch(drawSketch)} />
}

describe('useSketch', () => {
	let root: Root
	let target: HTMLElement

	beforeEach(() => {
		vi.useFakeTimers()

		const container = document.createElement('div')
		root = createRoot(container)
		act(() => root.render(<Sketch />))
		target = container.firstElementChild as HTMLElement
	})

	afterEach(() => {
		act(() => root.unmount())
		vi.useRealTimers()
	})

	it('draws immediately when the element gets its first size', () => {
		notify(
			[{ target, borderBoxSize: [{ inlineSize: 99.6, blockSize: 6 }] } as unknown as ResizeObserverEntry],
			observer,
		)

		expect(target.style.getPropertyValue('--sketch')).toBe('url("100x6")')
	})

	it('redraws once with the last size after resizing settles', () => {
		notify([{ target, borderBoxSize: [{ inlineSize: 100, blockSize: 6 }] } as unknown as ResizeObserverEntry], observer)
		drawSketch.mockClear()

		notify([{ target, borderBoxSize: [{ inlineSize: 200, blockSize: 6 }] } as unknown as ResizeObserverEntry], observer)
		notify([{ target, borderBoxSize: [{ inlineSize: 300, blockSize: 6 }] } as unknown as ResizeObserverEntry], observer)

		expect(drawSketch).not.toHaveBeenCalled()
		vi.runAllTimers()
		expect(drawSketch).toHaveBeenCalledOnce()
		expect(target.style.getPropertyValue('--sketch')).toBe('url("300x6")')
	})

	it.each([
		['width', 0, 6],
		['height', 100, 0],
	])('does not draw an element without %s', (_, inlineSize, blockSize) => {
		notify([{ target, borderBoxSize: [{ inlineSize, blockSize }] } as unknown as ResizeObserverEntry], observer)
		vi.runAllTimers()

		expect(drawSketch).not.toHaveBeenCalled()
	})

	it('does not redraw after unmount', () => {
		notify([{ target, borderBoxSize: [{ inlineSize: 100, blockSize: 6 }] } as unknown as ResizeObserverEntry], observer)
		notify([{ target, borderBoxSize: [{ inlineSize: 200, blockSize: 6 }] } as unknown as ResizeObserverEntry], observer)
		drawSketch.mockClear()

		act(() => root.unmount())
		vi.runAllTimers()

		expect(drawSketch).not.toHaveBeenCalled()
		expect(observer.unobserve).toHaveBeenCalledWith(target)
	})
})

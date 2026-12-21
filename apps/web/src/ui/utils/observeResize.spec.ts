import { describe, expect, it, vi } from 'vitest'

import { observeResize } from './observeResize'

const [observer] = vi.mocked(ResizeObserver).mock.instances
const [[notify]] = vi.mocked(ResizeObserver).mock.calls

describe('observeResize', () => {
	it('observes the element', () => {
		const element = document.createElement('div')

		observeResize(element, vi.fn())

		expect(observer.observe).toHaveBeenCalledWith(element)
	})

	it('notifies every callback registered on the resized element', () => {
		const element = document.createElement('div')
		const first = vi.fn()
		const second = vi.fn()
		const entry = { target: element } as unknown as ResizeObserverEntry
		observeResize(element, first)
		observeResize(element, second)

		notify([entry], observer)

		expect(first).toHaveBeenCalledWith(entry)
		expect(second).toHaveBeenCalledWith(entry)
	})

	it('does not notify callbacks of other elements', () => {
		const resized = document.createElement('div')
		const other = document.createElement('div')
		const onOtherResize = vi.fn()
		observeResize(resized, vi.fn())
		observeResize(other, onOtherResize)

		notify([{ target: resized } as unknown as ResizeObserverEntry], observer)

		expect(onOtherResize).not.toHaveBeenCalled()
	})

	it('stops notifying a callback after it unsubscribes', () => {
		const element = document.createElement('div')
		const onResize = vi.fn()
		const stop = observeResize(element, onResize)

		stop()
		notify([{ target: element } as unknown as ResizeObserverEntry], observer)

		expect(onResize).not.toHaveBeenCalled()
	})

	it('keeps observing while other callbacks remain', () => {
		const element = document.createElement('div')
		const stop = observeResize(element, vi.fn())
		observeResize(element, vi.fn())

		stop()

		expect(observer.unobserve).not.toHaveBeenCalled()
	})

	it('unobserves the element after the last callback unsubscribes', () => {
		const element = document.createElement('div')
		const stopFirst = observeResize(element, vi.fn())
		const stopSecond = observeResize(element, vi.fn())

		stopFirst()
		stopSecond()

		expect(observer.unobserve).toHaveBeenCalledWith(element)
	})

	it('ignores a repeated unsubscribe after the element is observed again', () => {
		const element = document.createElement('div')
		const onResize = vi.fn()
		const stopFirst = observeResize(element, vi.fn())
		stopFirst()
		observeResize(element, onResize)
		vi.mocked(observer.unobserve).mockClear()

		stopFirst()
		notify([{ target: element } as unknown as ResizeObserverEntry], observer)

		expect(observer.unobserve).not.toHaveBeenCalled()
		expect(onResize).toHaveBeenCalledOnce()
	})
})

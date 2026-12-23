type ResizeCallback = (entry: ResizeObserverEntry) => void

const callbacks = new WeakMap<Element, Set<ResizeCallback>>()

const observer = new ResizeObserver(entries => {
	for (const entry of entries) {
		callbacks.get(entry.target)?.forEach(onResize => onResize(entry))
	}
})

/**
 * Calls `onResize` when the element changes its size, and returns a function that stops it.
 * One observer is shared by the whole app, which is faster than creating one per component.
 */
export function observeResize(element: Element, onResize: ResizeCallback): () => void {
	const elementCallbacks = callbacks.get(element) ?? new Set()
	elementCallbacks.add(onResize)
	callbacks.set(element, elementCallbacks)
	observer.observe(element)

	return () => {
		if (!elementCallbacks.delete(onResize)) {
			return
		}

		if (elementCallbacks.size === 0) {
			observer.unobserve(element)
			callbacks.delete(element)
		}
	}
}

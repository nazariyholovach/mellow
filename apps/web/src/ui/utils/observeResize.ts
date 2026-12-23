type ResizeCallback = (entry: ResizeObserverEntry) => void

const callbacks = new WeakMap<Element, Set<ResizeCallback>>()

const observer = new ResizeObserver(entries => {
	for (const entry of entries) {
		callbacks.get(entry.target)?.forEach(onResize => onResize(entry))
	}
})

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

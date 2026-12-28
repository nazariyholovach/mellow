import { vi } from 'vitest'

vi.stubGlobal(
	'ResizeObserver',
	vi.fn(
		class {
			observe = vi.fn()
			unobserve = vi.fn()
			disconnect = vi.fn()
		},
	),
)

Object.defineProperty(navigator, 'locks', {
	value: { request: async (_name: string, callback: () => unknown) => callback() },
})

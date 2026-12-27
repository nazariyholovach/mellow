import type { RefCallback } from 'react'
import { cancelFrame, frame } from 'motion'

const fullLookDistance = 160

/**
 * A `ref` that tells css where the pointer is: sets `--look-x` and `--look-y` on the element, from -1 to 1.
 * Eyes use it to follow the cursor: the values grow with the distance until the pointer is `fullLookDistance` away.
 * The element is measured and changed at most once per frame, however often the pointer moves.
 */
export const followPointer: RefCallback<HTMLElement | SVGElement> = (node: HTMLElement | SVGElement) => {
	const pointer = { x: 0, y: 0 }
	const look = { x: 0, y: 0 }

	const measure = () => {
		const { left, top, width, height } = node.getBoundingClientRect()
		const x = pointer.x - left - width / 2
		const y = pointer.y - top - height / 2
		const distance = Math.max(Math.hypot(x, y), fullLookDistance)

		look.x = x / distance
		look.y = y / distance
	}

	const turn = () => {
		node.style.setProperty('--look-x', `${look.x}`)
		node.style.setProperty('--look-y', `${look.y}`)
	}

	const follow = ({ clientX, clientY }: PointerEvent) => {
		pointer.x = clientX
		pointer.y = clientY
		frame.read(measure)
		frame.render(turn)
	}

	window.addEventListener('pointermove', follow, { passive: true })

	return () => {
		window.removeEventListener('pointermove', follow)
		cancelFrame(measure)
		cancelFrame(turn)
	}
}

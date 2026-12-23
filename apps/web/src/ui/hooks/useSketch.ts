import { type RefCallback, useCallback, useState } from 'react'
import { debounce } from 'lodash-es'
import rough from 'roughjs'

import { observeResize } from '@/ui/utils'

const seeds = Array.from({ length: 6 }, () => rough.newSeed())

type DrawSketch = (node: HTMLElement, width: number, height: number, seed: number) => string

export function useSketch(drawSketch: DrawSketch): RefCallback<HTMLElement> {
	const [seed] = useState(() => seeds[Math.floor(Math.random() * seeds.length)])

	return useCallback(
		(node: HTMLElement): (() => void) => {
			const draw = (size: ResizeObserverSize): void => {
				node.style.setProperty(
					'--sketch',
					drawSketch(node, Math.round(size.inlineSize), Math.round(size.blockSize), seed),
				)
			}

			const redraw = debounce(draw, 150)
			let isDrawn = false

			const stopObserving = observeResize(node, ({ borderBoxSize: [size] }) => {
				const isHidden = size.inlineSize === 0 || size.blockSize === 0
				if (isHidden) {
					return
				}

				if (isDrawn) {
					redraw(size)
				} else {
					isDrawn = true
					draw(size)
				}
			})

			return () => {
				stopObserving()
				redraw.cancel()
			}
		},
		[drawSketch, seed],
	)
}

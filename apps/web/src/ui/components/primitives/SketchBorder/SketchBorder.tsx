import { type ComponentProps, type ReactElement, useCallback, useState } from 'react'
import { clsx } from 'clsx'
import { debounce } from 'lodash-es'
import rough from 'roughjs'

import { observeResize } from '@/ui/utils'

import styles from './SketchBorder.module.css'

const strokeWidth = 1.6
const settleDelay = 150
const maxCachedSketches = 500
const generator = rough.generator()
const seeds = Array.from({ length: 6 }, () => rough.newSeed())
const sketches = new Map<string, string>()

function createSketch(
	width: number,
	height: number,
	pad: number,
	cornerRadius: number,
	roughness: number,
	seed: number,
): string {
	const key = `${width}x${height}:${pad}:${cornerRadius}:${roughness}:${seed}`
	const cached = sketches.get(key)
	if (cached) {
		return cached
	}

	const right = width - pad
	const bottom = height - pad
	const radius = Math.min(cornerRadius, (width - pad * 2) / 2, (height - pad * 2) / 2)

	const outline = generator.path(
		`M${pad + radius} ${pad}H${right - radius}A${radius} ${radius} 0 0 1 ${right} ${pad + radius}V${bottom - radius}A${radius} ${radius} 0 0 1 ${right - radius} ${bottom}H${pad + radius}A${radius} ${radius} 0 0 1 ${pad} ${bottom - radius}V${pad + radius}A${radius} ${radius} 0 0 1 ${pad + radius} ${pad}Z`,
		{ roughness, bowing: roughness * 1.25, disableMultiStroke: true, seed },
	)

	const paths = generator
		.toPaths(outline)
		.map(({ d }) => `<path d="${d}"/>`)
		.join('')

	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}" fill="none" stroke="black" stroke-width="${strokeWidth}" stroke-linecap="round" stroke-linejoin="round">${paths}</svg>`
	const sketch = `url("data:image/svg+xml,${encodeURIComponent(svg)}")`

	if (sketches.size >= maxCachedSketches) {
		sketches.clear()
	}
	sketches.set(key, sketch)

	return sketch
}

type Props = Pick<ComponentProps<'span'>, 'className'> & {
	roughness?: number
}

export function SketchBorder({ roughness = 0.4, className }: Props): ReactElement {
	const [seed] = useState(() => seeds[Math.floor(Math.random() * seeds.length)])

	const observe = useCallback(
		(node: HTMLSpanElement): (() => void) => {
			const parent = node.parentElement
			if (!parent) {
				return () => undefined
			}

			const draw = (size: ResizeObserverSize): void => {
				const cornerRadius = parseFloat(getComputedStyle(parent).borderTopLeftRadius)
				const pad = (node.offsetWidth - parent.offsetWidth) / 2
				node.style.setProperty(
					'--sketch',
					createSketch(Math.round(size.inlineSize), Math.round(size.blockSize), pad, cornerRadius, roughness, seed),
				)
			}
			const redraw = debounce(draw, settleDelay)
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
		[roughness, seed],
	)

	return <span ref={observe} className={clsx(styles.root, className)} aria-hidden />
}

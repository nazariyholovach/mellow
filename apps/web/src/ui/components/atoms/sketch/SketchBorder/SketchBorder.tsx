import { type ComponentProps, type ReactElement, useCallback } from 'react'
import { clsx } from 'clsx'
import rough from 'roughjs'

import styles from './SketchBorder.module.css'

const strokeWidth = 1.6
const generator = rough.generator()
const seeds = new WeakMap<Element, number>()
const roughnesses = new WeakMap<Element, number>()
const drawnSizes = new WeakMap<Element, string>()
const pending = new Set<HTMLElement>()
const settleDelay = 150
let settleTimer: ReturnType<typeof setTimeout> | undefined

function draw(node: HTMLElement): void {
	const parent = node.parentElement
	const width = node.offsetWidth
	const height = node.offsetHeight
	const size = `${width}x${height}`
	if (!parent || drawnSizes.get(node) === size) {
		return
	}

	drawnSizes.set(node, size)

	const seed = seeds.get(node)
	const roughness = roughnesses.get(node) ?? 0
	const pad = (width - parent.offsetWidth) / 2
	const right = width - pad
	const bottom = height - pad
	const radius = Math.min(
		parseFloat(getComputedStyle(parent).borderTopLeftRadius),
		parent.offsetWidth / 2,
		parent.offsetHeight / 2,
	)

	const outline = generator.path(
		`M${pad + radius} ${pad}H${right - radius}A${radius} ${radius} 0 0 1 ${right} ${pad + radius}V${bottom - radius}A${radius} ${radius} 0 0 1 ${right - radius} ${bottom}H${pad + radius}A${radius} ${radius} 0 0 1 ${pad} ${bottom - radius}V${pad + radius}A${radius} ${radius} 0 0 1 ${pad + radius} ${pad}Z`,
		{ roughness, bowing: roughness * 1.25, disableMultiStroke: true, seed },
	)

	const paths = generator
		.toPaths(outline)
		.map(
			({ d }) =>
				`<path d="${d}" filter="url(#grain)" fill="none" stroke="black" stroke-width="${strokeWidth}" stroke-linecap="round" stroke-linejoin="round"/>`,
		)
		.join('')

	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}"><filter id="grain" x="-5%" y="-5%" width="110%" height="110%"><feTurbulence type="fractalNoise" baseFrequency="1.1" numOctaves="2" seed="${(seed ?? 1) % 97}"/><feColorMatrix type="matrix" values="0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 -1.4 1.8"/><feComposite in="SourceGraphic" operator="in"/></filter>${paths}</svg>`

	node.style.setProperty('--sketch', `url("data:image/svg+xml,${encodeURIComponent(svg)}")`)
}

const observer = new ResizeObserver(entries => {
	for (const { target } of entries) {
		const node = target as HTMLElement
		if (drawnSizes.has(node)) {
			pending.add(node)
		} else {
			draw(node)
		}
	}

	if (pending.size > 0) {
		clearTimeout(settleTimer)
		settleTimer = setTimeout(() => {
			pending.forEach(draw)
			pending.clear()
		}, settleDelay)
	}
})

type Props = Pick<ComponentProps<'span'>, 'className'> & {
	roughness?: number
}

export function SketchBorder({ roughness = 0.4, className }: Props): ReactElement {
	const observe = useCallback(
		(node: HTMLSpanElement): (() => void) => {
			seeds.set(node, seeds.get(node) ?? rough.newSeed())
			roughnesses.set(node, roughness)
			drawnSizes.delete(node)
			observer.observe(node)
			return () => {
				observer.unobserve(node)
				pending.delete(node)
			}
		},
		[roughness],
	)

	return <span ref={observe} className={clsx(styles.root, className)} aria-hidden />
}

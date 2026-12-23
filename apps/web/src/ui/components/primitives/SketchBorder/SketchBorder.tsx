import { type ComponentProps, type ReactElement, useCallback } from 'react'
import { clsx } from 'clsx'
import rough from 'roughjs'

import { useSketch } from '@/ui/hooks'
import { createSketch } from '@/ui/utils'

import styles from './SketchBorder.module.css'

const strokeWidth = 1.6
const generator = rough.generator()

function drawBorder(
	width: number,
	height: number,
	pad: number,
	cornerRadius: number,
	roughness: number,
	seed: number,
): string {
	const right = width - pad
	const bottom = height - pad
	const radius = Math.min(cornerRadius, (width - pad * 2) / 2, (height - pad * 2) / 2)

	const outline = generator.path(
		`M${pad + radius} ${pad}H${right - radius}A${radius} ${radius} 0 0 1 ${right} ${pad + radius}V${bottom - radius}A${radius} ${radius} 0 0 1 ${right - radius} ${bottom}H${pad + radius}A${radius} ${radius} 0 0 1 ${pad} ${bottom - radius}V${pad + radius}A${radius} ${radius} 0 0 1 ${pad + radius} ${pad}Z`,
		{ roughness, bowing: roughness * 1.25, disableMultiStroke: true, seed },
	)

	return generator
		.toPaths(outline)
		.map(({ d }) => `<path d="${d}" stroke-width="${strokeWidth}"/>`)
		.join('')
}

type Props = Pick<ComponentProps<'span'>, 'className'> & {
	roughness?: number
}

export function SketchBorder({ roughness = 0.4, className }: Props): ReactElement {
	const sketchRef = useSketch(
		useCallback(
			(node, width, height, seed) => {
				const parent = node.parentElement ?? node
				const cornerRadius = parseFloat(getComputedStyle(parent).borderTopLeftRadius)
				const pad = (node.offsetWidth - parent.offsetWidth) / 2

				return createSketch(`border:${pad}:${cornerRadius}:${roughness}:${seed}`, width, height, () =>
					drawBorder(width, height, pad, cornerRadius, roughness, seed),
				)
			},
			[roughness],
		),
	)

	return <span ref={sketchRef} className={clsx(styles.root, className)} aria-hidden />
}

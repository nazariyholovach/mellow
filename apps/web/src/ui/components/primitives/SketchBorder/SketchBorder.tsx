import { type ComponentProps, type ReactElement, useCallback } from 'react'
import { clsx } from 'clsx'
import rough from 'roughjs'

import { useSketch } from '@/ui/hooks'
import { createSketch } from '@/ui/utils'

import styles from './SketchBorder.module.css'

const strokeWidth = 1.6
const dashPattern = '7 7'
const maxBowedLength = 300
const generator = rough.generator()

function drawBorder(
	width: number,
	height: number,
	pad: number,
	cornerRadius: number,
	roughness: number,
	dashed: boolean,
	seed: number,
): string {
	const right = width - pad
	const bottom = height - pad
	const radius = Math.min(cornerRadius, (width - pad * 2) / 2, (height - pad * 2) / 2)

	const outline = generator.path(
		`M${pad + radius} ${pad}H${right - radius}A${radius} ${radius} 0 0 1 ${right} ${pad + radius}V${bottom - radius}A${radius} ${radius} 0 0 1 ${right - radius} ${bottom}H${pad + radius}A${radius} ${radius} 0 0 1 ${pad} ${bottom - radius}V${pad + radius}A${radius} ${radius} 0 0 1 ${pad + radius} ${pad}Z`,
		{
			roughness,
			bowing: Math.min(1, maxBowedLength / Math.max(width, height)),
			disableMultiStroke: true,
			preserveVertices: true,
			seed,
		},
	)

	const dashes = dashed ? ` stroke-dasharray="${dashPattern}"` : ''
	const paths = generator
		.toPaths(outline)
		.map(({ d }) => `<path d="${d}"/>`)
		.join('')

	return `<g stroke-width="${strokeWidth}"${dashes}>${paths}</g>`
}

type Props = Pick<ComponentProps<'span'>, 'className'> & {
	roughness?: number
	dashed?: boolean
}

export function SketchBorder({ roughness = 1, dashed = false, className }: Props): ReactElement {
	const sketchRef = useSketch(
		useCallback(
			(node, width, height, seed) => {
				const parent = node.parentElement ?? node
				const cornerRadius = parseFloat(getComputedStyle(parent).borderTopLeftRadius)
				const pad = (node.offsetWidth - parent.offsetWidth) / 2

				return createSketch(`border:${pad}:${cornerRadius}:${roughness}:${dashed}:${seed}`, width, height, () =>
					drawBorder(width, height, pad, cornerRadius, roughness, dashed, seed),
				)
			},
			[roughness, dashed],
		),
	)

	return <span ref={sketchRef} className={clsx(styles.root, className)} aria-hidden />
}

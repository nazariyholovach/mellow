import { type ComponentProps, type ReactElement, useCallback } from 'react'
import { clsx } from 'clsx'
import rough from 'roughjs'

import { useSketch } from '@/ui/hooks'
import type { Spacing } from '@/ui/styles/tokens/spacing'
import { createSketch } from '@/ui/utils'

import { variants } from './Divider.constants'
import styles from './Divider.module.css'

const roughness = 0.8
const maxBowedLength = 300
const generator = rough.generator()

function drawDivider(
	variant: keyof typeof variants,
	length: number,
	thickness: number,
	vertical: boolean,
	seed: number,
): string {
	const { strokeWidth, getLines } = variants[variant]
	const middle = thickness / 2

	const paths = getLines(length)
		.map(([startX, endX, y], index) =>
			generator.line(startX, middle + y, endX, middle + y, {
				roughness,
				bowing: Math.min(1, maxBowedLength / length),
				disableMultiStroke: true,
				seed: seed + index,
			}),
		)
		.flatMap(line => generator.toPaths(line))
		.map(({ d }) => `<path d="${d}"/>`)
		.join('')

	const swapAxes = vertical ? ' transform="matrix(0 1 1 0 0 0)"' : ''

	return `<g stroke-width="${strokeWidth}"${swapAxes}>${paths}</g>`
}

type Props = Omit<ComponentProps<'div'>, 'ref' | 'children'> & {
	vertical?: boolean
	variant?: keyof typeof variants
	spacing?: Spacing
}

export function Divider({ vertical = false, variant = 'pencil', spacing, className, ...props }: Props): ReactElement {
	const sketchRef = useSketch(
		useCallback(
			(_, width, height, seed) => {
				const [length, thickness] = vertical ? [height, width] : [width, height]

				return createSketch(`divider:${variant}:${vertical}:${seed}`, width, height, () =>
					drawDivider(variant, length, thickness, vertical, seed),
				)
			},
			[variant, vertical],
		),
	)

	return (
		<div
			className={clsx(styles.root, vertical && styles.vertical, className)}
			data-gap={spacing}
			role="separator"
			aria-orientation={vertical ? 'vertical' : 'horizontal'}
			{...props}
			ref={sketchRef}
		/>
	)
}

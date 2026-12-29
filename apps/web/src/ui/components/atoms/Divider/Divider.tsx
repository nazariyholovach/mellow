import { type ComponentProps, useCallback } from 'react'
import { clsx } from 'clsx'
import rough from 'roughjs'

import { Flex } from '@/ui/components/primitives'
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
) {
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
	label?: string
	spacing?: Spacing
}

export function Divider({ vertical = false, variant = 'pencil', label, spacing, className, ...props }: Props) {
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
		<Flex
			className={clsx(styles.root, vertical && styles.vertical, className)}
			vertical={vertical}
			gap="sm"
			align="center"
			data-spacing={spacing}
			role="separator"
			aria-orientation={vertical ? 'vertical' : 'horizontal'}
			aria-label={label}
			{...props}
		>
			<span ref={sketchRef} className={styles.line} />
			{label && (
				<>
					<span className={styles.label}>{label}</span>
					<span ref={sketchRef} className={styles.line} />
				</>
			)}
		</Flex>
	)
}

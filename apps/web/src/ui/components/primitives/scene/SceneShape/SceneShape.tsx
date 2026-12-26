import { SceneDrawing } from '@/ui/components/primitives/scene/SceneDrawing/SceneDrawing'
import type { Tone } from '@/ui/styles/tokens/tones'

import { shapes } from './SceneShape.constants'
import styles from './SceneShape.module.css'

type Props = {
	shape: keyof typeof shapes
	label: string
	tone?: Tone
	x: number
	y: number
}

export function SceneShape({ shape, label, ...props }: Props) {
	const { silhouette, details, labelY } = shapes[shape]

	return (
		<SceneDrawing silhouette={silhouette} details={details} {...props}>
			<text className={styles.label} y={labelY} data-step="write">
				{label}
			</text>
		</SceneDrawing>
	)
}

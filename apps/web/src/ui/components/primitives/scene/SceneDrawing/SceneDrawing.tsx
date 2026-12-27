import type { ReactNode } from 'react'

import { SceneStrokes } from '@/ui/components/primitives/scene/SceneStrokes/SceneStrokes'
import type { Tone } from '@/ui/styles/tokens/tones'

import styles from './SceneDrawing.module.css'

type Props = {
	x?: number
	y?: number
	silhouette?: string
	details?: string
	tone?: Tone
	fill?: string
	children?: ReactNode
}

export function SceneDrawing({ x = 0, y = 0, silhouette = '', details = '', tone = 'pink', fill, children }: Props) {
	return (
		<g transform={`translate(${x} ${y})`} data-tone={tone} data-part>
			<g className={styles.body} data-position={`${x} ${y}`}>
				{silhouette && <path className={styles.fill} d={silhouette} style={{ fill }} data-step="color" />}
				<SceneStrokes path={silhouette + details} />
				{children}
			</g>
		</g>
	)
}

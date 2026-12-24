import type { ReactElement } from 'react'
import { clsx } from 'clsx'

import type { Size } from '@/ui/styles/tokens/sizes'
import type { Tone } from '@/ui/styles/tokens/tones'

import styles from './SceneText.module.css'

type Props = {
	x: number
	y: number
	size?: Size
	markerTone?: Tone
	children: string
}

export function SceneText({ x, y, size = 'md', markerTone, children }: Props): ReactElement {
	return (
		<g className={clsx(styles.root, styles[size])} data-tone={markerTone} data-part>
			{markerTone && <path className={styles.marker} data-step="mark" />}
			<text x={x} y={y} data-step="write">
				{children}
			</text>
		</g>
	)
}

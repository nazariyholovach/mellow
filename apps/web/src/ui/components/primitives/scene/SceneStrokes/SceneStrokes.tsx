import type { ReactElement } from 'react'

import { createStrokes } from '@/ui/utils'

import styles from './SceneStrokes.module.css'

type Props = {
	path: string
}

export function SceneStrokes({ path }: Props): ReactElement[] {
	return createStrokes(path).map(stroke => (
		<path key={stroke} className={styles.root} d={stroke} pathLength={1} data-step="draw" />
	))
}

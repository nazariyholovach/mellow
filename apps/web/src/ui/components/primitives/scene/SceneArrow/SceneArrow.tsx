import type { ReactElement } from 'react'

import { SceneStrokes } from '@/ui/components/primitives/scene/SceneStrokes/SceneStrokes'
import { createArrowPath, type Point } from '@/ui/utils'

import styles from './SceneArrow.module.css'

type Props = {
	from: Point
	to: Point
	label?: string
}

export function SceneArrow({ from, to, label }: Props): ReactElement {
	const { line, head, label: labelPoint } = createArrowPath(from, to)

	return (
		<g data-part>
			<SceneStrokes path={line + head} />
			{label && (
				<text
					className={styles.label}
					x={labelPoint.x}
					y={labelPoint.y}
					textAnchor={labelPoint.anchor}
					data-step="write"
				>
					{label}
				</text>
			)}
		</g>
	)
}

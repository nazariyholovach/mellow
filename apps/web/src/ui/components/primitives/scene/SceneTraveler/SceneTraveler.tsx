import type { ReactElement, ReactNode } from 'react'

import { createArrowPath, type Point } from '@/ui/utils'

type Props = {
	from: Point
	to: Point
	children: ReactNode
}

export function SceneTraveler({ from, to, children }: Props): ReactElement {
	return (
		<g data-part>
			<g
				style={{ offsetPath: `path("${createArrowPath(from, to).line}")` }}
				data-target={`${to.x} ${to.y}`}
				data-step="travel"
			>
				{children}
			</g>
		</g>
	)
}

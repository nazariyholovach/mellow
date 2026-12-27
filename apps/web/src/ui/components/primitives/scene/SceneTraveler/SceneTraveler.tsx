import type { ReactNode } from 'react'

import { SceneMotion } from '@/ui/components/primitives/scene/SceneMotion/SceneMotion'
import { createArrowPath, type Point } from '@/ui/utils'

type Props = {
	from: Point
	to: Point
	children: ReactNode
}

export function SceneTraveler({ from, to, children }: Props) {
	return (
		<SceneMotion path={createArrowPath(from, to).line} target={to}>
			{children}
		</SceneMotion>
	)
}

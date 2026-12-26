import type { ReactNode } from 'react'

import type { Point } from '@/ui/utils'

type Props = {
	path: string
	target?: Point
	secondsPerLap?: number
	children: ReactNode
}

export function SceneMotion({ path, target, secondsPerLap, children }: Props) {
	return (
		<g data-part>
			<g
				style={{ offsetPath: `path("${path}")`, offsetRotate: '0deg' }}
				data-target={target && `${target.x} ${target.y}`}
				data-seconds-per-lap={secondsPerLap}
				data-step={secondsPerLap ? 'loop' : 'travel'}
			>
				{children}
			</g>
		</g>
	)
}

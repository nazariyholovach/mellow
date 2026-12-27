import { useId, useState } from 'react'
import { AnimatePresence, motion, MotionConfig } from 'motion/react'
import rough from 'roughjs'

import { Critter, SceneDrawing } from '@/ui/components/primitives'

import styles from './NotFoundScene.module.css'

const residents = ['cat', 'frog', 'bear', 'chick', 'imp', 'dog'] as const
const hiddenBelow = { y: 210 }

const hole =
	'M-118 4l14-38-4-18 32-20 18-22 30 4 22-14 32 12 28-6 20 26 30 14-2 28 18 26-14 34 4 22-32 18-18 24-34-6-24 14-32-12-28 6-16-26-32-16 6-26z'
const tornFlaps = 'M-104-34l28-38-46-2zM54-98l50 40-6-46zM78 70l-52 18 58 24zM-106 54l48 42-54-4z'

const generator = rough.generator()
const [hatching, outline] = generator.toPaths(
	generator.path('M92 0H136V122H164V160H136V204H90V160H0V124ZM90 62V122H44Z', {
		roughness: 1.1,
		bowing: 0.6,
		preserveVertices: true,
		fill: 'currentcolor',
		fillStyle: 'hachure',
		hachureGap: 9,
		seed: 4,
	}),
)

export function NotFoundScene() {
	const clipId = useId()
	const [visits, setVisits] = useState(0)
	const resident = residents[visits % residents.length]

	return (
		<MotionConfig reducedMotion="user">
			<svg className={styles.root} viewBox="0 0 720 270" role="img" aria-label="404">
				<g transform="translate(40 34)">
					<path className={styles.hatching} d={hatching.d} />
					<path className={styles.outline} d={outline.d} />
				</g>
				<g transform="translate(516 34)">
					<path className={styles.hatching} d={hatching.d} />
					<path className={styles.outline} d={outline.d} />
				</g>
				<g transform="translate(360 142)">
					<clipPath id={clipId}>
						<path d={hole} />
						<rect x={-130} y={-300} width={260} height={300} />
					</clipPath>
					<path d={hole} fill="var(--color-ink)" />
					<g clipPath={`url(#${clipId})`}>
						<AnimatePresence mode="wait">
							<motion.g
								key={resident}
								className={styles.resident}
								initial={hiddenBelow}
								animate={{ y: 0 }}
								exit={hiddenBelow}
								transition={{ type: 'spring', duration: 0.5, bounce: 0.25 }}
								onClick={() => setVisits(visits + 1)}
							>
								<g transform="translate(-108 -104) scale(5.4)" strokeWidth={1}>
									<Critter name={resident} followsPointer />
								</g>
							</motion.g>
						</AnimatePresence>
					</g>
					<SceneDrawing silhouette={tornFlaps} fill="var(--color-surface)" />
					<SceneDrawing details={hole} />
				</g>
			</svg>
		</MotionConfig>
	)
}

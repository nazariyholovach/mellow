import { type ComponentProps, type ReactElement, useRef, useState } from 'react'

import { SketchScene } from '@/ui/components/molecules'
import { Grid } from '@/ui/components/primitives'

import styles from './SceneSlider.module.css'

type Props = {
	children: ReactElement<ComponentProps<typeof SketchScene>>[]
}

export function SceneSlider({ children: scenes }: Props) {
	const [selected, setSelected] = useState(0)
	const dotsRef = useRef<HTMLDivElement>(null)
	const current = selected < scenes.length ? selected : 0

	if (scenes.length === 0) {
		return null
	}

	return (
		<Grid gap="sm">
			<SketchScene
				{...scenes[current].props}
				key={current}
				onProgress={progress => dotsRef.current?.style.setProperty('--progress', `${progress}`)}
				onFinish={scenes.length > 1 ? () => setSelected((current + 1) % scenes.length) : undefined}
			/>
			<div ref={dotsRef} className={styles.dots}>
				{scenes.map(({ props: { label } }, index) => (
					<button
						key={label}
						className={styles.dot}
						type="button"
						aria-label={label}
						aria-current={index === current}
						onClick={() => setSelected(index)}
					>
						<svg className={styles.circle} viewBox="0 0 22 22" aria-hidden>
							<path className={styles.scribble} d="m5 9 5-5-5 11 11-10-9 13 11-9-6 9 6-4" pathLength={1} />
							<path d="M11 2c6-1 10 4 9 9 0 6-5 10-10 9-5 0-9-4-8-10 0-5 4-8 10-7.5" />
						</svg>
					</button>
				))}
			</div>
		</Grid>
	)
}

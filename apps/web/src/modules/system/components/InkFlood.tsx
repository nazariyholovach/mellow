import { clsx } from 'clsx'

import { Critter, SceneDrawing } from '@/ui/components/primitives'

import styles from './InkFlood.module.css'

type Props = {
	className?: string
}

export function InkFlood({ className }: Props) {
	return (
		<div className={clsx(styles.root, className)} aria-hidden>
			<div className={clsx(styles.wave, styles['back-wave'])} />
			<svg className={styles.bottle} viewBox="-46 -46 92 92">
				<g transform="rotate(-24)">
					<SceneDrawing
						silhouette="M-34-24H34q8 0 8 8V34q0 8-8 8H-34q-8 0-8-8V-16q0-8 8-8"
						fill="var(--color-surface)"
					/>
					<path d="M-41 10H41V34q0 8-8 8H-33q-8 0-8-8Z" fill="var(--color-pink)" />
					<SceneDrawing silhouette="M-18-42H18V-24H-18Z" fill="var(--color-petal)" />
					<text className={styles.label} y={4}>
						ink
					</text>
				</g>
			</svg>
			<svg className={styles.boat} viewBox="-120 -132 240 184">
				<SceneDrawing silhouette="M-84 0L0-128 84 0Z" fill="var(--color-surface)" />
				<g transform="translate(-72 -118) scale(3.6)" strokeWidth={1.3}>
					<Critter name="frog" followsPointer />
				</g>
				<SceneDrawing
					silhouette="M-116-14L-44 6H44L116-14 74 48H-74Z"
					details="M-44 6L-74 48M44 6L74 48"
					fill="var(--color-surface)"
				/>
			</svg>
			<div className={styles.wave} />
		</div>
	)
}

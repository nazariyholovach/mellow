import { Critter, SceneDrawing } from '@/ui/components/primitives'

import styles from './MailScene.module.css'

export function MailScene() {
	return (
		<svg className={styles.root} viewBox="-20 -12 280 222" role="img" aria-label="A letter from Mellow">
			<SceneDrawing silhouette="M0 82 120 0 240 82V200H0Z" />
			<g transform="translate(36 -8) scale(4.2)" strokeWidth={1}>
				<Critter name="cat" followsPointer />
			</g>
			<SceneDrawing
				silhouette="M0 82 120 150 240 82V200H0Z"
				details="M0 200 86 131M240 200 154 131"
				fill="var(--color-surface)"
			/>
		</svg>
	)
}

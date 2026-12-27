import type { Tone } from '@/ui/styles/tokens/tones'

import styles from './FlowDot.module.css'

const labelGap = 6

type Props = {
	label?: string
	tone?: Tone
	radius?: number
}

export function FlowDot({ label, tone = 'pink', radius = 7 }: Props) {
	return (
		<g data-tone={tone}>
			<circle className={styles.root} r={radius} />
			{label && (
				<text className={styles.label} y={-radius - labelGap}>
					{label}
				</text>
			)}
		</g>
	)
}

import type { ReactElement } from 'react'

import type { Tone } from '@/ui/styles/tokens/tones'

import styles from './Pencil.module.css'

type Props = {
	name?: string
	tone?: Tone
}

export function Pencil({ name = 'Mello', tone = 'pink' }: Props): ReactElement {
	return (
		<g className={styles.root} data-tone={tone} data-tool>
			<path className={styles.body} d="M0 0 4-15 23-34Q27-37 31-33L33-31Q37-27 34-23L15-4Z" />
			<path className={styles.wood} d="M0 0 4-15 15-4Z" />
			<path className={styles.lead} d="M0 0 2-6 6-2Z" />
			<rect x={18} y={2} width={56} height={21} rx={10.5} />
			<text className={styles.name} x={46} y={16.5}>
				{name}
			</text>
		</g>
	)
}

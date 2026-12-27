import { clsx } from 'clsx'

import type { Size } from '@/ui/styles/tokens/sizes'
import type { Tone } from '@/ui/styles/tokens/tones'

import styles from './Spinner.module.css'

type Props = {
	tone?: Tone
	size?: Size
	className?: string
}

export function Spinner({ tone, size, className }: Props) {
	return (
		<svg className={clsx(styles.root, className)} viewBox="0 0 24 24" data-tone={tone} data-size={size} aria-hidden>
			<path className={styles.circle} d="M15 2C6 2 1 9 3 15S13 23 18 18 22 6 14 4 6 6 5 9" pathLength={100} />
		</svg>
	)
}

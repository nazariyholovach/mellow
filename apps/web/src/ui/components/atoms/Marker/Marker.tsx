import type { ComponentProps } from 'react'
import { clsx } from 'clsx'

import type { Tone } from '@/ui/styles/tokens/tones'

import styles from './Marker.module.css'

type Props = ComponentProps<'span'> & {
	tone?: Tone
}

export function Marker({ tone = 'pink', className, ...props }: Props) {
	return <span className={clsx(styles.root, className)} data-tone={tone} {...props} />
}

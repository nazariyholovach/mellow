import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'

import styles from './Heading.module.css'

const defaultSizes = { 1: 'xl', 2: 'lg', 3: 'md', 4: 'sm' } as const

type Props = ComponentProps<'h1'> & {
	level: keyof typeof defaultSizes
	size?: 'sm' | 'md' | 'lg' | 'xl'
	ellipsis?: boolean
}

export function Heading({
	level,
	size = defaultSizes[level],
	ellipsis = false,
	className,
	...props
}: Props): ReactElement {
	const Tag = `h${level}` as const

	return <Tag className={clsx(styles.root, styles[size], ellipsis && styles.ellipsis, className)} {...props} />
}

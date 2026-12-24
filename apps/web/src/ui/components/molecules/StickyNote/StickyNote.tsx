import type { ComponentProps, ReactElement, ReactNode } from 'react'
import { clsx } from 'clsx'

import { Text } from '@/ui/components/atoms'
import { SketchBorder } from '@/ui/components/primitives'
import type { Tone } from '@/ui/styles/tokens/tones'

import styles from './StickyNote.module.css'

type Props = Omit<ComponentProps<'div'>, 'title'> & {
	title?: ReactNode
	tone?: Tone
	rotation?: number
}

export function StickyNote({
	title,
	tone = 'amber',
	rotation = -2,
	className,
	style,
	children,
	...props
}: Props): ReactElement {
	return (
		<div
			className={clsx(styles.root, className)}
			style={{ rotate: `${rotation}deg`, ...style }}
			data-tone={tone}
			{...props}
		>
			<SketchBorder className={styles.border} />
			{title && (
				<Text className={styles.title} variant="hand" strong>
					{title}
				</Text>
			)}
			<Text as="div" variant="hand">
				{children}
			</Text>
		</div>
	)
}

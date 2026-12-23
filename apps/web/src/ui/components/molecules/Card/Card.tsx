import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'

import { Flex, SketchBorder } from '@/ui/components/primitives'
import type { Tone } from '@/ui/styles/tokens/tones'

import styles from './Card.module.css'

type Props = ComponentProps<'div'> & {
	horizontal?: boolean
	tone?: Tone
	dashed?: boolean
	hoverable?: boolean
}

export function Card({
	horizontal = false,
	tone,
	dashed = false,
	hoverable = false,
	className,
	children,
	...props
}: Props): ReactElement {
	return (
		<div className={clsx(styles.root, hoverable && styles.hoverable, className)} data-tone={tone} {...props}>
			<div className={styles.sheet}>
				{hoverable && !dashed && <SketchBorder className={styles.echo} />}
				<Flex
					vertical={!horizontal}
					gap="xs"
					className={clsx(styles.surface, horizontal && styles.horizontal, dashed && styles.dashed)}
				>
					{children}
				</Flex>
				<SketchBorder className={styles.border} dashed={dashed} />
			</div>
		</div>
	)
}

export function CardMedia({ className, ...props }: ComponentProps<'div'>): ReactElement {
	return <div className={clsx(styles.media, className)} {...props} />
}

export function CardBody({ className, ...props }: ComponentProps<typeof Flex>): ReactElement {
	return <Flex vertical gap="2xs" className={clsx(styles.body, className)} {...props} />
}

export function CardFooter({ className, ...props }: ComponentProps<typeof Flex>): ReactElement {
	return <Flex align="center" justify="between" gap="sm" className={clsx(styles.footer, className)} {...props} />
}

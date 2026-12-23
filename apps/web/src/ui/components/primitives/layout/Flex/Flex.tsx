import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'

import type { Spacing } from '@/ui/styles/tokens/spacing'

import styles from './Flex.module.css'

type Props = ComponentProps<'div'> & {
	inline?: boolean
	vertical?: boolean
	wrap?: boolean
	gap?: Spacing
	align?: 'start' | 'center' | 'end' | 'baseline'
	justify?: 'center' | 'end' | 'between' | 'around' | 'evenly'
}

export function Flex({
	inline = false,
	vertical = false,
	wrap = false,
	gap = 'md',
	align,
	justify,
	className,
	...props
}: Props): ReactElement {
	return (
		<div
			className={clsx(
				styles.root,
				inline && styles.inline,
				vertical && styles.vertical,
				wrap && styles.wrap,
				align && styles[`align-${align}`],
				justify && styles[`justify-${justify}`],
				className,
			)}
			data-gap={gap}
			{...props}
		/>
	)
}

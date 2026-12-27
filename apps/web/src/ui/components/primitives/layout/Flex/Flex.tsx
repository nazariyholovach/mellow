import type { ComponentPropsWithoutRef } from 'react'
import { clsx } from 'clsx'

import type { Spacing } from '@/ui/styles/tokens/spacing'

import styles from './Flex.module.css'

type Props = ComponentPropsWithoutRef<'div'> & {
	as?: 'div' | 'main' | 'section' | 'header' | 'footer' | 'nav'
	inline?: boolean
	vertical?: boolean
	wrap?: boolean
	gap?: Spacing
	align?: 'start' | 'center' | 'end' | 'baseline'
	justify?: 'center' | 'end' | 'between' | 'around' | 'evenly'
}

export function Flex({
	as: Tag = 'div',
	inline = false,
	vertical = false,
	wrap = false,
	gap = 'md',
	align,
	justify,
	className,
	...props
}: Props) {
	return (
		<Tag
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

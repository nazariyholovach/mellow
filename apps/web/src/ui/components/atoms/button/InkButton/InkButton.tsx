import type { ComponentProps } from 'react'
import { clsx } from 'clsx'
import { Slot } from 'radix-ui'

import { SketchBorder } from '@/ui/components/primitives'
import type { Size } from '@/ui/styles/tokens/sizes'
import type { Tone } from '@/ui/styles/tokens/tones'

import styles from './InkButton.module.css'

type Props = ComponentProps<'button'> & {
	variant?: 'fill' | 'inverse'
	tone?: Tone
	size?: Size
	asChild?: boolean
}

export function InkButton({
	variant = 'fill',
	tone = 'pink',
	size = 'md',
	type = 'button',
	asChild = false,
	className,
	children,
	...props
}: Props) {
	const Root = asChild ? Slot.Root : 'button'

	return (
		<Root
			className={clsx(styles.root, className)}
			data-variant={variant}
			data-tone={tone}
			data-size={size}
			type={asChild ? undefined : type}
			{...props}
		>
			<span className={styles.ink} aria-hidden>
				<span className={styles.fill} />
			</span>
			<SketchBorder className={styles.border} />
			<Slot.Slottable>{children}</Slot.Slottable>
		</Root>
	)
}

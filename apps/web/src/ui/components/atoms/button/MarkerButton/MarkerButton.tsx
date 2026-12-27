import type { ComponentProps } from 'react'
import { clsx } from 'clsx'
import { ArrowRight } from 'lucide-react'
import { Slot } from 'radix-ui'

import type { Size } from '@/ui/styles/tokens/sizes'
import type { Tone } from '@/ui/styles/tokens/tones'

import styles from './MarkerButton.module.css'

type Props = ComponentProps<'button'> & {
	tone?: Tone
	size?: Size
	asChild?: boolean
}

export function MarkerButton({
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
			data-tone={tone}
			data-size={size}
			type={asChild ? undefined : type}
			{...props}
		>
			<Slot.Slottable child={children}>{label => <span className={styles.label}>{label}</span>}</Slot.Slottable>
			<ArrowRight className={styles.arrow} size={16} />
		</Root>
	)
}

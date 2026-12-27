import type { ComponentProps } from 'react'
import { clsx } from 'clsx'
import { Slot } from 'radix-ui'

import { SketchBorder, Spinner } from '@/ui/components/primitives'
import type { Size } from '@/ui/styles/tokens/sizes'
import type { Tone } from '@/ui/styles/tokens/tones'

import styles from './ChalkButton.module.css'

type Props = ComponentProps<'button'> & {
	variant?: 'filled' | 'outline'
	tone?: Tone
	size?: Size
	asChild?: boolean
	isLoading?: boolean
}

export function ChalkButton({
	variant = 'filled',
	tone = 'pink',
	size = 'md',
	type = 'button',
	asChild = false,
	isLoading = false,
	disabled,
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
			disabled={disabled || isLoading}
			aria-busy={isLoading || undefined}
			{...props}
		>
			<SketchBorder className={styles.border} />
			{isLoading && <Spinner className={styles.spinner} />}
			<span className={styles.dot} aria-hidden />
			<Slot.Slottable child={children}>{label => <span className={styles.label}>{label}</span>}</Slot.Slottable>
		</Root>
	)
}

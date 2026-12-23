import { type ComponentProps, type ReactElement, type ReactNode, useRef } from 'react'
import { Popover as PopoverPrimitive } from 'radix-ui'

import { FloatingPanel } from '@/ui/components/primitives'

import styles from './Popover.module.css'

type Props = ComponentProps<typeof PopoverPrimitive.Root> &
	Pick<ComponentProps<typeof PopoverPrimitive.Content>, 'side' | 'align' | 'className' | 'aria-label'> & {
		trigger: ReactNode
	}

export function Popover({
	trigger,
	side,
	align = 'start',
	className,
	'aria-label': ariaLabel,
	children,
	...props
}: Props): ReactElement {
	const triggerRef = useRef<HTMLButtonElement>(null)

	return (
		<PopoverPrimitive.Root {...props}>
			<PopoverPrimitive.Trigger ref={triggerRef} asChild>
				{trigger}
			</PopoverPrimitive.Trigger>
			<PopoverPrimitive.Portal>
				<PopoverPrimitive.Content
					asChild
					side={side}
					align={align}
					sideOffset={10}
					collisionPadding={12}
					className={className}
					aria-label={ariaLabel}
					onEscapeKeyDown={() => triggerRef.current?.focus({ preventScroll: true, focusVisible: false })}
				>
					<FloatingPanel>
						<div className={styles.content}>{children}</div>
					</FloatingPanel>
				</PopoverPrimitive.Content>
			</PopoverPrimitive.Portal>
		</PopoverPrimitive.Root>
	)
}

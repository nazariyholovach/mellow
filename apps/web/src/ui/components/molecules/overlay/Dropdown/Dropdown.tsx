import { type ComponentProps, type ReactElement, type ReactNode, useRef } from 'react'
import { clsx } from 'clsx'
import { ChevronRight } from 'lucide-react'
import { DropdownMenu as DropdownPrimitive } from 'radix-ui'

import { Kbd } from '@/ui/components/atoms'
import { CheckMark, FloatingPanel, ListLabel, ListRow, ListRows } from '@/ui/components/primitives'

import styles from './Dropdown.module.css'

type Props = ComponentProps<typeof DropdownPrimitive.Root> &
	Pick<ComponentProps<typeof DropdownPrimitive.Content>, 'side' | 'align' | 'className'> & {
		trigger: ReactNode
	}

export function Dropdown({ trigger, side, align = 'start', className, children, ...props }: Props): ReactElement {
	const triggerRef = useRef<HTMLButtonElement>(null)

	return (
		<DropdownPrimitive.Root {...props}>
			<DropdownPrimitive.Trigger ref={triggerRef} asChild>
				{trigger}
			</DropdownPrimitive.Trigger>
			<DropdownPrimitive.Portal>
				<DropdownPrimitive.Content
					asChild
					loop
					side={side}
					align={align}
					sideOffset={10}
					collisionPadding={12}
					className={className}
					onCloseAutoFocus={() => triggerRef.current?.focus({ preventScroll: true, focusVisible: false })}
				>
					<FloatingPanel>
						<ListRows>{children}</ListRows>
					</FloatingPanel>
				</DropdownPrimitive.Content>
			</DropdownPrimitive.Portal>
		</DropdownPrimitive.Root>
	)
}

type ItemProps = ComponentProps<typeof DropdownPrimitive.Item> & {
	icon?: ReactNode
	shortcut?: string[]
	danger?: boolean
}

export function DropdownItem({ icon, shortcut, danger, children, ...props }: ItemProps): ReactElement {
	return (
		<DropdownPrimitive.Item asChild {...props}>
			<ListRow icon={icon} end={shortcut && <Kbd keys={shortcut} />} danger={danger}>
				{children}
			</ListRow>
		</DropdownPrimitive.Item>
	)
}

export function DropdownCheckboxItem({
	children,
	...props
}: ComponentProps<typeof DropdownPrimitive.CheckboxItem>): ReactElement {
	return (
		<DropdownPrimitive.CheckboxItem asChild onSelect={event => event.preventDefault()} {...props}>
			<ListRow
				end={
					<DropdownPrimitive.ItemIndicator asChild>
						<CheckMark />
					</DropdownPrimitive.ItemIndicator>
				}
			>
				{children}
			</ListRow>
		</DropdownPrimitive.CheckboxItem>
	)
}

export function DropdownRadioGroup(props: ComponentProps<typeof DropdownPrimitive.RadioGroup>): ReactElement {
	return <DropdownPrimitive.RadioGroup {...props} />
}

export function DropdownRadioItem({
	children,
	...props
}: ComponentProps<typeof DropdownPrimitive.RadioItem>): ReactElement {
	return (
		<DropdownPrimitive.RadioItem asChild onSelect={event => event.preventDefault()} {...props}>
			<ListRow
				end={
					<DropdownPrimitive.ItemIndicator asChild>
						<CheckMark />
					</DropdownPrimitive.ItemIndicator>
				}
			>
				{children}
			</ListRow>
		</DropdownPrimitive.RadioItem>
	)
}

type SubProps = ComponentProps<typeof DropdownPrimitive.Sub> & {
	label: ReactNode
	icon?: ReactNode
	disabled?: boolean
}

export function DropdownSub({ label, icon, disabled, children, ...props }: SubProps): ReactElement {
	return (
		<DropdownPrimitive.Sub {...props}>
			<DropdownPrimitive.SubTrigger asChild disabled={disabled}>
				<ListRow icon={icon} end={<ChevronRight size={14} />}>
					{label}
				</ListRow>
			</DropdownPrimitive.SubTrigger>
			<DropdownPrimitive.Portal>
				<DropdownPrimitive.SubContent asChild loop sideOffset={12} alignOffset={-8} collisionPadding={12}>
					<FloatingPanel>
						<ListRows>{children}</ListRows>
					</FloatingPanel>
				</DropdownPrimitive.SubContent>
			</DropdownPrimitive.Portal>
		</DropdownPrimitive.Sub>
	)
}

export function DropdownLabel({ children, ...props }: ComponentProps<typeof DropdownPrimitive.Label>): ReactElement {
	return (
		<DropdownPrimitive.Label asChild {...props}>
			<ListLabel>{children}</ListLabel>
		</DropdownPrimitive.Label>
	)
}

export function DropdownSeparator({
	className,
	...props
}: ComponentProps<typeof DropdownPrimitive.Separator>): ReactElement {
	return <DropdownPrimitive.Separator className={clsx(styles.separator, className)} {...props} />
}

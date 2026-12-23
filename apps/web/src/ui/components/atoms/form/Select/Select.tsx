import { type ComponentProps, type ReactElement, type ReactNode, useImperativeHandle, useRef } from 'react'
import { clsx } from 'clsx'
import { ChevronDown, ChevronUp } from 'lucide-react'
import { Select as SelectPrimitive } from 'radix-ui'

import { CheckMark, FloatingPanel, ListLabel, ListRow, ListRows, SketchBorder } from '@/ui/components/primitives'
import { returnFocus } from '@/ui/utils'

import styles from './Select.module.css'

type Props = Pick<
	ComponentProps<typeof SelectPrimitive.Root>,
	'value' | 'defaultValue' | 'onValueChange' | 'name' | 'required' | 'disabled'
> &
	Omit<ComponentProps<'button'>, 'value' | 'defaultValue' | 'name' | 'disabled'> & {
		placeholder?: string
	}

export function Select({
	value,
	defaultValue,
	onValueChange,
	name,
	required,
	disabled,
	placeholder,
	ref,
	className,
	children,
	...props
}: Props): ReactElement {
	const triggerRef = useRef<HTMLButtonElement>(null)
	useImperativeHandle(ref, () => triggerRef.current!)

	return (
		<SelectPrimitive.Root
			value={value}
			defaultValue={defaultValue}
			onValueChange={onValueChange}
			name={name}
			required={required}
			disabled={disabled}
		>
			<SelectPrimitive.Trigger ref={triggerRef} className={clsx(styles.trigger, className)} {...props}>
				<SketchBorder className={styles.border} />
				<SelectPrimitive.Value placeholder={placeholder} />
				<SelectPrimitive.Icon asChild>
					<ChevronDown className={styles.chevron} size={16} />
				</SelectPrimitive.Icon>
			</SelectPrimitive.Trigger>
			<SelectPrimitive.Portal>
				<SelectPrimitive.Content
					asChild
					position="popper"
					sideOffset={10}
					collisionPadding={12}
					onCloseAutoFocus={() => returnFocus(triggerRef.current)}
				>
					<FloatingPanel>
						<SelectPrimitive.ScrollUpButton className={styles.scroll}>
							<ChevronUp size={14} />
						</SelectPrimitive.ScrollUpButton>
						<SelectPrimitive.Viewport asChild>
							<ListRows>{children}</ListRows>
						</SelectPrimitive.Viewport>
						<SelectPrimitive.ScrollDownButton className={styles.scroll}>
							<ChevronDown size={14} />
						</SelectPrimitive.ScrollDownButton>
					</FloatingPanel>
				</SelectPrimitive.Content>
			</SelectPrimitive.Portal>
		</SelectPrimitive.Root>
	)
}

type ItemProps = ComponentProps<typeof SelectPrimitive.Item> & {
	icon?: ReactNode
}

export function SelectItem({ icon, children, ...props }: ItemProps): ReactElement {
	return (
		<SelectPrimitive.Item asChild {...props}>
			<ListRow
				end={
					<SelectPrimitive.ItemIndicator asChild>
						<CheckMark />
					</SelectPrimitive.ItemIndicator>
				}
			>
				<SelectPrimitive.ItemText>
					<span className={styles.text}>
						{icon}
						{children}
					</span>
				</SelectPrimitive.ItemText>
			</ListRow>
		</SelectPrimitive.Item>
	)
}

type GroupProps = ComponentProps<typeof SelectPrimitive.Group> & {
	label: ReactNode
}

export function SelectGroup({ label, children, ...props }: GroupProps): ReactElement {
	return (
		<SelectPrimitive.Group {...props}>
			<SelectPrimitive.Label asChild>
				<ListLabel>{label}</ListLabel>
			</SelectPrimitive.Label>
			{children}
		</SelectPrimitive.Group>
	)
}

import { type ComponentProps, useState } from 'react'
import { Eye, EyeOff } from 'lucide-react'

import { Input } from '@/ui/components/atoms'

import styles from './PasswordInput.module.css'

type Props = Omit<ComponentProps<typeof Input>, 'type' | 'end'>

export function PasswordInput({ disabled, ...props }: Props) {
	const [isVisible, setIsVisible] = useState(false)
	const ToggleIcon = isVisible ? EyeOff : Eye

	return (
		<Input
			type={isVisible ? 'text' : 'password'}
			end={
				<button
					className={styles.toggle}
					type="button"
					disabled={disabled}
					aria-label={isVisible ? 'Hide password' : 'Show password'}
					onClick={() => setIsVisible(!isVisible)}
				>
					<ToggleIcon size={18} aria-hidden />
				</button>
			}
			disabled={disabled}
			{...props}
		/>
	)
}

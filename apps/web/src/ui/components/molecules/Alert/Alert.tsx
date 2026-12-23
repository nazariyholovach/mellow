import type { ComponentProps, ReactElement, ReactNode } from 'react'
import { clsx } from 'clsx'
import { CircleCheck, CircleX, Info, TriangleAlert } from 'lucide-react'

import { Text } from '@/ui/components/atoms'
import { Flex, SketchBorder } from '@/ui/components/primitives'

import styles from './Alert.module.css'

const statuses = {
	info: { tone: 'blue', icon: Info, role: 'status' },
	success: { tone: 'green', icon: CircleCheck, role: 'status' },
	warning: { tone: 'amber', icon: TriangleAlert, role: 'alert' },
	error: { tone: 'red', icon: CircleX, role: 'alert' },
} as const

type Props = Omit<ComponentProps<'div'>, 'title'> & {
	title: ReactNode
	status?: keyof typeof statuses
}

export function Alert({ title, status = 'info', className, children, ...props }: Props): ReactElement {
	const { tone, icon: Icon, role } = statuses[status]

	return (
		<Flex align="start" gap="sm" className={clsx(styles.root, className)} data-tone={tone} role={role} {...props}>
			<SketchBorder className={styles.border} />
			<Icon className={styles.icon} size={20} aria-hidden />
			<div>
				<Text strong>{title}</Text>
				{children && <Text as="div">{children}</Text>}
			</div>
		</Flex>
	)
}

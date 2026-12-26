import type { ReactNode } from 'react'

import { Logo } from '@/ui/components/atoms'
import { StickyNote, TapedPaper } from '@/ui/components/molecules'
import { Flex } from '@/ui/components/primitives'

import styles from './AuthLayout.module.css'
import { AuthScene } from './AuthScene'

type Props = {
	children: ReactNode
}

export function AuthLayout({ children }: Props) {
	return (
		<main className={styles.root}>
			<Flex vertical gap="lg">
				<Logo withName />
				{children}
			</Flex>
			<TapedPaper className={styles.preview}>
				<AuthScene />
				<StickyNote className={styles['top-note']} rotation={5}>
					draw it, don’t just say it
				</StickyNote>
				<StickyNote className={styles['bottom-note']} tone="blue" rotation={-5}>
					no art skills needed
				</StickyNote>
			</TapedPaper>
		</main>
	)
}

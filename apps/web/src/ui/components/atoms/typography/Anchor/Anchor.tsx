import type { ComponentProps } from 'react'
import { createLink } from '@tanstack/react-router'
import { clsx } from 'clsx'

import styles from './Anchor.module.css'

export const Anchor = createLink(({ className, ...props }: ComponentProps<'a'>) => (
	<a className={clsx(styles.root, className)} {...props} />
))

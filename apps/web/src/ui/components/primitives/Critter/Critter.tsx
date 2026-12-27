import { type CSSProperties, useState } from 'react'

import { followPointer } from '@/ui/utils'

import { type CritterName, critters } from './Critter.constants'
import styles from './Critter.module.css'

const maxBlinkDelay = 6

type Props = {
	name: CritterName
	followsPointer?: boolean
}

export function Critter({ name, followsPointer = false }: Props) {
	const [blinkDelay] = useState(() => `${(-Math.random() * maxBlinkDelay).toFixed(2)}s`)

	return (
		<g
			ref={followsPointer ? followPointer : undefined}
			className={styles.root}
			style={{ '--blink-delay': blinkDelay } as CSSProperties}
		>
			{critters[name].drawing}
		</g>
	)
}

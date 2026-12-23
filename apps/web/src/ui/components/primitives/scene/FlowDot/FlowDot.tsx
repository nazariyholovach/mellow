import type { ReactElement } from 'react'

import styles from './FlowDot.module.css'

export function FlowDot(): ReactElement {
	return <circle className={styles.root} r={7} />
}

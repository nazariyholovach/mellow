import type { ReactElement, ReactNode } from 'react'

import { Pencil, SceneText } from '@/ui/components/primitives'
import { useScenePlayer } from '@/ui/hooks'

import { notePosition, titlePosition } from './SketchScene.constants'
import styles from './SketchScene.module.css'

type Props = Parameters<typeof useScenePlayer>[0] & {
	label: string
	width?: number
	height?: number
	tool?: ReactNode
	children?: ReactNode
}

export function SketchScene({
	label,
	width = 560,
	height = 540,
	tool = <Pencil />,
	children,
	...playerOptions
}: Props): ReactElement {
	const sceneRef = useScenePlayer(playerOptions)

	return (
		<svg
			ref={sceneRef}
			className={styles.root}
			style={{ aspectRatio: width / height }}
			viewBox={`0 0 ${width} ${height}`}
			role="img"
			aria-label={label}
		>
			{children}
			<g data-tool>{tool}</g>
		</svg>
	)
}

type TextProps = {
	children: string
}

export function SceneTitle({ children }: TextProps): ReactElement {
	return (
		<SceneText {...titlePosition} size="lg" markerTone="pink">
			{children}
		</SceneText>
	)
}

export function SceneNote({ children }: TextProps): ReactElement {
	return (
		<SceneText {...notePosition} markerTone="amber">
			{children}
		</SceneText>
	)
}

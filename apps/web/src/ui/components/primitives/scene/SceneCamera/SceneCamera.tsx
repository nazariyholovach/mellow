type Props = {
	x: number
	y: number
	width: number
	height: number
}

export function SceneCamera({ x, y, width, height }: Props) {
	return (
		<g data-part>
			<g data-view={`${x} ${y} ${width} ${height}`} data-step="look" />
		</g>
	)
}

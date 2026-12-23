export type Point = { x: number; y: number }

const nodeReach = { x: 88, y: 66 }
const maxBend = 44
const headLength = 14
const headAngle = 0.5
const labelGap = 20

type ArrowPath = {
	line: string
	head: string
	label: Point & { anchor: 'start' | 'middle' | 'end' }
}

/**
 * Calculates a curved arrow between the centers of two shapes, stopping before their edges.
 * Returns the svg paths of the line and the head, and the place for the label.
 */
export function createArrowPath(from: Point, to: Point): ArrowPath {
	const dx = to.x - from.x
	const dy = to.y - from.y
	const distance = Math.hypot(dx, dy) || 1

	const cut = Math.min(0.45, 1 / Math.max(Math.abs(dx) / nodeReach.x, Math.abs(dy) / nodeReach.y))
	const start = { x: from.x + dx * cut, y: from.y + dy * cut }
	const end = { x: to.x - dx * cut, y: to.y - dy * cut }

	const side = { x: dy / distance, y: -dx / distance }
	const sideAnchor = side.x > 0 ? 'start' : 'end'
	const bend = Math.min(maxBend, distance * (1 - cut * 2) * 0.2)
	const control = {
		x: (start.x + end.x) / 2 + side.x * bend,
		y: (start.y + end.y) / 2 + side.y * bend,
	}

	const angle = Math.atan2(end.y - control.y, end.x - control.x)
	const [leftTip, rightTip] = [headAngle, -headAngle].map(
		turn => `${end.x - headLength * Math.cos(angle + turn)} ${end.y - headLength * Math.sin(angle + turn)}`,
	)

	return {
		line: `M${start.x} ${start.y}Q${control.x} ${control.y} ${end.x} ${end.y}`,
		head: `M${leftTip}L${end.x} ${end.y}L${rightTip}`,
		label: {
			x: (start.x + end.x) / 2 + side.x * (bend / 2 + labelGap),
			y: (start.y + end.y) / 2 + side.y * (bend / 2 + labelGap),
			anchor: Math.abs(side.x) < 0.35 ? 'middle' : sideAnchor,
		},
	}
}

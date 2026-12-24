import { memoize, round } from 'lodash-es'
import rough from 'roughjs'

const generator = rough.generator()

/**
 * Makes a clean svg path look hand-drawn, and returns one path for every time the pencil touches the paper.
 * Rough.js returns every side of a shape separately, so they are joined here to be drawn in one go.
 */
export const createStrokes = memoize((path: string): string[] => {
	if (!path) {
		return []
	}

	const [{ ops }] = generator.path(path, {
		roughness: 0.9,
		bowing: 0.7,
		disableMultiStroke: true,
		preserveVertices: true,
		seed: 7,
	}).sets

	const strokes: string[] = []
	let position = ''

	for (const { op, data } of ops) {
		const points = data.map(value => round(value, 2))
		const end = points.slice(-2).join(' ')

		if (op !== 'move') {
			strokes[strokes.length - 1] += `C${points.join(' ')}`
		} else if (end !== position) {
			strokes.push(`M${end}`)
		}

		position = end
	}

	return strokes
})

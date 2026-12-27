import { clamp, noop } from 'lodash-es'
import { mix } from 'motion'

import type { Point } from './createArrowPath'
import type { Clip } from './createTimeline'

const drawSpeed = 420
const writeSpeed = 170
const toolSpeed = 800
const cameraDuration = 1.6
const loopDuration = 60
const partPause = 0.25
const finishedPause = 3.2
const finishedLaps = 1.5
const restMargin = 80

/**
 * Reads a rendered scene and lists everything that has to happen to draw it: move the pencil here, draw this line,
 * color that shape, write this word. Each of these is a clip, and `createTimeline` plays them.
 */
export function createSceneClips(scene: SVGSVGElement) {
	const clips: Clip[] = []
	let slowestLap = 0
	const tool = scene.querySelector<SVGElement>('[data-tool]')!
	const toScene = scene.getScreenCTM()!.inverse()
	let view = scene.getAttribute('viewBox')!.split(' ').map(Number)

	const getRestPoint = () => ({ x: view[0] + view[2] - restMargin, y: view[1] + view[3] - restMargin })
	let position = getRestPoint()

	const moveTool = ({ x, y }: Point) => tool.setAttribute('transform', `translate(${x} ${y})`)

	const moveToolTo = (end: Point) => {
		const start = position
		const dx = end.x - start.x
		const dy = end.y - start.y
		const curve = { x: start.x + dx / 2 + dy * 0.18, y: start.y + dy / 2 - dx * 0.18 }

		clips.push({
			duration: Math.min(Math.hypot(dx, dy) / toolSpeed + 0.12, 0.8),
			update: progress => {
				const rest = 1 - progress
				moveTool({
					x: rest ** 2 * start.x + 2 * rest * progress * curve.x + progress ** 2 * end.x,
					y: rest ** 2 * start.y + 2 * rest * progress * curve.y + progress ** 2 * end.y,
				})
			},
		})
		position = end
	}

	const getOrigin = (element: SVGGraphicsElement) => {
		const { e, f } = toScene.multiply(element.getScreenCTM()!)

		return { x: e, y: f }
	}

	const draw = (path: SVGPathElement) => {
		// Measuring a path outside of the page doesn't make the browser recalculate the layout on every frame
		const outline = path.cloneNode() as SVGPathElement
		const length = outline.getTotalLength()
		const origin = getOrigin(path)

		const getPoint = (progress: number) => {
			const { x, y } = outline.getPointAtLength(length * progress)

			return { x: origin.x + x, y: origin.y + y }
		}

		moveToolTo(getPoint(0))
		clips.push({
			duration: clamp(length / drawSpeed, 0.12, 1.2),
			update: progress => {
				path.style.visibility = progress > 0 ? 'inherit' : 'hidden'
				path.style.strokeDashoffset = `${1 - progress}`
				moveTool(getPoint(progress))
			},
		})
		position = getPoint(1)
	}

	const color = (shape: SVGElement) => {
		clips.push({
			duration: 0.6,
			overlapsNext: true,
			update: progress => {
				shape.style.opacity = `${progress}`
				shape.style.transform = `translate(${progress * 8 - 5}px, ${progress * 7 - 4}px)`
			},
		})
	}

	const write = (text: SVGTextElement) => {
		const { x, y, width, height } = text.getBBox()
		const origin = getOrigin(text)
		const start = { x: origin.x + x, y: origin.y + y + height * 0.75 }
		const letters = text.textContent.length

		moveToolTo(start)
		clips.push({
			duration: clamp(width / writeSpeed, 0.45, 1.8),
			update: progress => {
				text.style.clipPath = progress < 1 ? `inset(-20% ${100 - progress * 100}% -20% -10%)` : 'none'
				moveTool({
					x: start.x + width * progress,
					y: start.y - Math.abs(Math.sin(progress * letters * 2)) * 7,
				})
			},
		})
		position = { x: start.x + width, y: start.y }
	}

	const mark = (path: SVGPathElement) => {
		const text = path.parentElement!.querySelector('text')!
		const { x, y, width, height } = text.getBBox()
		const origin = getOrigin(text)
		const start = { x: origin.x + x, y: origin.y + y + height * 0.68 }

		moveToolTo(start)
		clips.push({
			duration: clamp(width / drawSpeed, 0.12, 1.2),
			update: progress => {
				path.style.visibility = progress > 0 ? 'inherit' : 'hidden'
				path.setAttribute('d', `M${x} ${y + height * 0.68}h${width * progress}`)
				moveTool({ x: start.x + width * progress, y: start.y })
			},
		})
		position = { x: start.x + width, y: start.y }
	}

	const travel = (traveler: SVGElement) => {
		const target = scene.querySelector<SVGElement>(`[data-position="${traveler.dataset.target}"]`)

		clips.push(
			{
				duration: 1.1,
				update: progress => {
					traveler.style.visibility = progress > 0 && progress < 1 ? 'inherit' : 'hidden'
					traveler.style.offsetDistance = `${progress * 100}%`
				},
			},
			{
				duration: 0.5,
				overlapsNext: true,
				update: progress => {
					target?.style.setProperty('transform', `scale(${1 + Math.sin(Math.PI * progress) * 0.09})`)
				},
			},
		)
	}

	const loop = (traveler: SVGElement) => {
		const secondsPerLap = Number(traveler.dataset.secondsPerLap)
		slowestLap = Math.max(slowestLap, secondsPerLap)

		// Goes on in the background while the rest of the scene is drawn
		clips.push({
			duration: loopDuration,
			overlapsNext: true,
			isLinear: true,
			update: progress => {
				const laps = (progress * loopDuration) / secondsPerLap
				traveler.style.visibility = progress > 0 ? 'inherit' : 'hidden'
				traveler.style.offsetDistance = `${(laps % 1) * 100}%`
			},
		})
	}

	const look = (camera: SVGElement) => {
		const nextView = camera.dataset.view!.split(' ').map(Number)
		const mixView = mix(view, nextView)
		const mixPosition = mix(position, {
			x: nextView[0] + nextView[2] / 2,
			y: nextView[1] + nextView[3] / 2,
		})

		clips.push({
			duration: cameraDuration,
			update: progress => {
				scene.setAttribute('viewBox', mixView(progress).join(' '))
				moveTool(mixPosition(progress))
			},
		})
		view = nextView
		position = mixPosition(1)
	}

	const pause = (duration: number) => {
		clips.push({ duration, update: noop })
	}

	for (const part of scene.querySelectorAll('[data-part]:not([data-part] *)')) {
		part.querySelectorAll<SVGPathElement>('[data-step="draw"]').forEach(draw)
		part.querySelectorAll<SVGPathElement>('[data-step="color"]').forEach(color)
		part.querySelectorAll<SVGTextElement>('[data-step="write"]').forEach(write)
		part.querySelectorAll<SVGPathElement>('[data-step="mark"]').forEach(mark)
		part.querySelectorAll<SVGGElement>('[data-step="travel"]').forEach(travel)
		part.querySelectorAll<SVGGElement>('[data-step="look"]').forEach(look)
		part.querySelectorAll<SVGGElement>('[data-step="loop"]').forEach(loop)
		pause(partPause)
	}

	moveToolTo(getRestPoint())
	pause(Math.max(finishedPause, slowestLap * finishedLaps))

	return clips
}

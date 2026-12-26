import { SceneNote, SceneTitle, SketchScene } from '@/ui/components/molecules'
import { FlowDot, SceneDrawing, SceneMotion, SceneShape } from '@/ui/components/primitives'

const sun = { x: 280, y: 275 }

const planets = [
	{ name: 'Venus', tone: 'violet', radiusX: 100, radiusY: 76, secondsPerLap: 2.5 },
	{ name: 'Earth', tone: 'blue', radiusX: 168, radiusY: 125, secondsPerLap: 4 },
	{ name: 'Mars', tone: 'red', radiusX: 238, radiusY: 175, secondsPerLap: 7.5 },
] as const

export function AuthScene() {
	return (
		<SketchScene label="Why is a year longer on Mars?">
			<SceneTitle>Why is a year longer on Mars?</SceneTitle>
			<SceneShape shape="circle" label="Sun" tone="amber" {...sun} />
			{planets.map(({ name, tone, radiusX, radiusY, secondsPerLap }) => {
				const halfOrbit = `a${radiusX} ${radiusY} 0 0 0`
				const orbit = `M${sun.x - radiusX} ${sun.y}${halfOrbit} ${radiusX * 2} 0${halfOrbit} ${-radiusX * 2} 0`

				return (
					<g key={name}>
						<g opacity={0.45}>
							<SceneDrawing x={0} y={0} details={orbit} />
						</g>
						<SceneMotion path={orbit} secondsPerLap={secondsPerLap}>
							<FlowDot label={name} tone={tone} radius={13} />
						</SceneMotion>
					</g>
				)
			})}
			<SceneNote>a longer way, at a slower speed</SceneNote>
		</SketchScene>
	)
}

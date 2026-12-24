import { FlowDot, Pencil, SceneArrow, SceneShape, SceneText, SceneTraveler } from '@/ui/components/primitives'
import preview from '#storybook/preview'

import { SceneNote, SceneTitle, SketchScene } from './SketchScene'

const meta = preview.meta({
	component: SketchScene,
	decorators: [
		Story => (
			<div style={{ width: 'min(32rem, 90vw)' }}>
				<Story />
			</div>
		),
	],
})

const ocean = { shape: 'box', label: 'Ocean', tone: 'blue', x: 110, y: 400 } as const
const sky = { shape: 'cloud', label: 'Cloud', tone: 'violet', x: 280, y: 130 } as const
const ground = { shape: 'box', label: 'Rain', tone: 'green', x: 450, y: 360 } as const

export const Default = meta.story({
	args: {
		label: 'Where does rain come from?',
		children: (
			<>
				<SceneTitle>Where does rain come from?</SceneTitle>
				<SceneShape {...ocean} />
				<SceneShape {...sky} />
				<SceneShape {...ground} />
				<SceneArrow from={ocean} to={sky} label="evaporates" />
				<SceneArrow from={sky} to={ground} label="condenses" />
				<SceneArrow from={ground} to={ocean} label="flows back" />
				<SceneNote>and round it goes again!</SceneNote>
				<SceneTraveler from={ocean} to={sky}>
					<FlowDot />
				</SceneTraveler>
				<SceneTraveler from={sky} to={ground}>
					<FlowDot />
				</SceneTraveler>
				<SceneTraveler from={ground} to={ocean}>
					<FlowDot />
				</SceneTraveler>
			</>
		),
	},
})

export const Shapes = meta.story({
	args: {
		label: 'All shapes',
		children: (
			<>
				<SceneShape shape="box" label="box" tone="pink" x={90} y={120} />
				<SceneShape shape="circle" label="circle" tone="violet" x={280} y={120} />
				<SceneShape shape="browser" label="browser" tone="blue" x={470} y={120} />
				<SceneShape shape="database" label="database" tone="green" x={90} y={270} />
				<SceneShape shape="document" label="document" tone="amber" x={280} y={270} />
				<SceneShape shape="cloud" label="cloud" tone="violet" x={470} y={270} />
				<SceneShape shape="sun" label="sun" tone="amber" x={90} y={420} />
				<SceneShape shape="leaf" label="leaf" tone="green" x={280} y={420} />
				<SceneShape shape="person" label="person" tone="pink" x={470} y={420} />
			</>
		),
	},
})

export const TextOnly = meta.story({
	args: {
		label: 'Remember to drink water',
		tool: <Pencil name="Anna" />,
		children: (
			<SceneText x={280} y={270} size="lg" markerTone="blue">
				Remember to drink water
			</SceneText>
		),
	},
})

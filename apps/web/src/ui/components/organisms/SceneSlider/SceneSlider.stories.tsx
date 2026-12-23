import { SceneNote, SceneTitle, SketchScene } from '@/ui/components/molecules'
import { FlowDot, SceneArrow, SceneShape, SceneTraveler } from '@/ui/components/primitives'
import preview from '#storybook/preview'

import { SceneSlider } from './SceneSlider'

const light = { shape: 'sun', label: 'Light', tone: 'amber', x: 110, y: 150 } as const
const leaf = { shape: 'leaf', label: 'Leaf', tone: 'green', x: 420, y: 260 } as const
const sugar = { shape: 'box', label: 'Sugar', tone: 'pink', x: 170, y: 420 } as const
const browser = { shape: 'browser', label: 'Browser', tone: 'blue', x: 110, y: 130 } as const
const api = { shape: 'box', label: 'Go API', tone: 'pink', x: 430, y: 260 } as const
const postgres = { shape: 'database', label: 'Postgres', tone: 'green', x: 160, y: 410 } as const

const meta = preview.meta({
	component: SceneSlider,
	decorators: [
		Story => (
			<div style={{ width: 'min(32rem, 90vw)' }}>
				<Story />
			</div>
		),
	],
	args: {
		children: [
			<SketchScene key="plants" label="What do plants eat?">
				<SceneTitle>What do plants eat?</SceneTitle>
				<SceneShape {...light} />
				<SceneShape {...leaf} />
				<SceneShape {...sugar} />
				<SceneArrow from={light} to={leaf} label="shines on" />
				<SceneArrow from={leaf} to={sugar} label="makes" />
				<SceneNote>sunlight turns into food</SceneNote>
				<SceneTraveler from={light} to={leaf}>
					<FlowDot />
				</SceneTraveler>
				<SceneTraveler from={leaf} to={sugar}>
					<FlowDot />
				</SceneTraveler>
			</SketchScene>,
			<SketchScene key="signIn" label="How does signing in work?">
				<SceneTitle>How does signing in work?</SceneTitle>
				<SceneShape {...browser} />
				<SceneShape {...api} />
				<SceneShape {...postgres} />
				<SceneArrow from={browser} to={api} label="email + password" />
				<SceneArrow from={api} to={postgres} label="check the hash" />
				<SceneNote>the token stays in a cookie ♡</SceneNote>
				<SceneTraveler from={browser} to={api}>
					<FlowDot />
				</SceneTraveler>
				<SceneTraveler from={api} to={postgres}>
					<FlowDot />
				</SceneTraveler>
			</SketchScene>,
		],
	},
})

export const Default = meta.story()

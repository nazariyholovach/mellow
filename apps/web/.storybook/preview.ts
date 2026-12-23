import { definePreview } from '@storybook/react-vite'

import '../src/ui/styles/globals.css'

export default definePreview({
	addons: [],
	parameters: {
		layout: 'centered',
		controls: { expanded: true },
		actions: { disable: true },
		docs: { disable: true },
	},
})

import { createElement } from 'react'
import { definePreview } from '@storybook/react-vite'
import { createMemoryHistory, createRootRoute, createRouter, RouterContextProvider } from '@tanstack/react-router'

import '../src/ui/styles/globals.css'

const router = createRouter({ routeTree: createRootRoute(), history: createMemoryHistory() })

export default definePreview({
	addons: [],
	decorators: [Story => createElement(RouterContextProvider, { router, children: createElement(Story) })],
	parameters: {
		layout: 'centered',
		controls: { expanded: true },
		actions: { disable: true },
		docs: { disable: true },
	},
})

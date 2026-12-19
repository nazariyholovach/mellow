import { defineMain } from '@storybook/react-vite/node'

export default defineMain({
	stories: [{ directory: '../src/ui/components', files: '**/*.stories.tsx' }],
	framework: '@storybook/react-vite',
	typescript: { reactDocgen: 'react-docgen-typescript' },
})

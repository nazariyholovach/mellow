import preview from '#storybook/preview'

import { Alert } from './Alert'

const meta = preview.meta({
	component: Alert,
	args: { title: 'Anna joined', children: 'You can now draw together.' },
})

export const Info = meta.story()
export const Success = meta.story({
	args: { status: 'success', title: 'Board exported', children: 'The file is in your downloads.' },
})
export const Warning = meta.story({
	args: { status: 'warning', title: "You're offline", children: 'Changes are saved locally.' },
})
export const Error = meta.story({
	args: { status: 'error', title: 'Export failed', children: 'Check your connection.' },
})

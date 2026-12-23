import preview from '#storybook/preview'

import { Select, SelectGroup, SelectItem } from './Select'

const meta = preview.meta({
	component: Select,
	args: { 'aria-label': 'Permission', placeholder: 'Choose a permission', style: { width: '16rem' } },
	render: args => (
		<Select {...args}>
			<SelectItem value="view">Can view</SelectItem>
			<SelectItem value="comment">Can comment</SelectItem>
			<SelectItem value="edit">Can edit</SelectItem>
		</Select>
	),
})

export const Default = meta.story({ args: { defaultValue: 'edit' } })
export const Placeholder = meta.story()
export const Invalid = meta.story({ args: { 'aria-invalid': true } })
export const Disabled = meta.story({ args: { defaultValue: 'view', disabled: true } })
export const Grouped = meta.story({
	args: { 'aria-label': 'Export format', placeholder: 'Export as' },
	render: args => (
		<Select {...args}>
			<SelectGroup label="Image">
				<SelectItem value="png">PNG</SelectItem>
				<SelectItem value="svg">SVG</SelectItem>
			</SelectGroup>
			<SelectGroup label="Document">
				<SelectItem value="pdf">PDF</SelectItem>
				<SelectItem value="pptx" disabled>
					PowerPoint
				</SelectItem>
			</SelectGroup>
		</Select>
	),
})

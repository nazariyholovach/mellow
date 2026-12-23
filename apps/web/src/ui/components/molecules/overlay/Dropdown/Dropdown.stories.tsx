import { Copy, Download, FileText, Image, Pencil, Trash2 } from 'lucide-react'

import { ChalkButton, InkButton } from '@/ui/components/atoms'
import preview from '#storybook/preview'

import {
	Dropdown,
	DropdownCheckboxItem,
	DropdownItem,
	DropdownLabel,
	DropdownRadioGroup,
	DropdownRadioItem,
	DropdownSeparator,
	DropdownSub,
} from './Dropdown'

const meta = preview.meta({ component: Dropdown })

export const Actions = meta.story({
	args: {
		trigger: <InkButton>Board actions</InkButton>,
		children: (
			<>
				<DropdownItem icon={<Pencil size={16} />} shortcut={['F2']}>
					Rename
				</DropdownItem>
				<DropdownItem icon={<Copy size={16} />} shortcut={['⌘D']}>
					Duplicate
				</DropdownItem>
				<DropdownSub label="Export" icon={<Download size={16} />}>
					<DropdownItem icon={<Image size={16} />}>PNG image</DropdownItem>
					<DropdownItem icon={<FileText size={16} />}>PDF document</DropdownItem>
				</DropdownSub>
				<DropdownSeparator />
				<DropdownItem icon={<Trash2 size={16} />} danger>
					Delete board
				</DropdownItem>
			</>
		),
	},
})

export const Settings = meta.story({
	args: {
		trigger: <ChalkButton variant="outline">View</ChalkButton>,
		children: (
			<>
				<DropdownLabel>Show</DropdownLabel>
				<DropdownCheckboxItem checked>Rulers</DropdownCheckboxItem>
				<DropdownCheckboxItem disabled>Comments</DropdownCheckboxItem>
				<DropdownSeparator />
				<DropdownLabel>Grid</DropdownLabel>
				<DropdownRadioGroup value="dots">
					<DropdownRadioItem value="dots">Dots</DropdownRadioItem>
					<DropdownRadioItem value="lines">Lines</DropdownRadioItem>
				</DropdownRadioGroup>
			</>
		),
	},
})

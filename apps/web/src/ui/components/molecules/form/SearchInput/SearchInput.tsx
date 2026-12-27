import type { ComponentProps } from 'react'
import { Search } from 'lucide-react'

import { Input } from '@/ui/components/atoms'

type Props = Omit<ComponentProps<typeof Input>, 'type' | 'start'>

export function SearchInput(props: Props) {
	return <Input type="search" start={<Search size={18} aria-hidden />} {...props} />
}

import preview from '#storybook/preview'

import { Spinner } from './Spinner'

const meta = preview.meta({ component: Spinner })

export const Default = meta.story()
export const Colored = meta.story({ args: { tone: 'pink', size: 'lg' } })

import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'

import styles from './Image.module.css'

type Props = Omit<ComponentProps<'img'>, 'src' | 'srcSet' | 'alt' | 'width' | 'height' | 'loading'> & {
	src: { src: string; srcSet: string; width: number; height: number }
	alt: string
	width?: number
	height?: number
	priority?: boolean
}

export function Image({ src, alt, width, height, sizes, priority = false, className, ...props }: Props): ReactElement {
	width ??= height ? Math.round((height * src.width) / src.height) : src.width
	height ??= Math.round((width * src.height) / src.width)

	return (
		<img
			{...props}
			className={clsx(styles.root, className)}
			alt={alt}
			width={width}
			height={height}
			sizes={sizes ?? `(max-width: ${width}px) 100vw, ${width}px`}
			loading={priority ? 'eager' : 'lazy'}
			fetchPriority={priority ? 'high' : 'auto'}
			srcSet={src.srcSet}
			src={src.src}
		/>
	)
}

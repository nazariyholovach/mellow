import type { Plugin } from 'vite'
import { imagetools } from 'vite-imagetools'

const imageWidths = [640, 1200, 1920]

export function imageImport(): Plugin {
	return imagetools({
		defaultDirectives: url =>
			new URLSearchParams(
				url.searchParams.has('image') ? { w: imageWidths.join(';'), format: 'webp', as: 'image' } : {},
			),
		extendOutputFormats: formats => ({
			...formats,
			image: () => variants => {
				const largest = variants[variants.length - 1]

				return {
					src: largest.src,
					srcSet: variants.map(({ src, info }) => `${src} ${info.width}w`).join(', '),
					width: largest.info.width,
					height: largest.info.height,
				}
			},
		}),
	})
}

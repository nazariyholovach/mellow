const maxCachedSketches = 500
const sketches = new Map<string, string>()

/**
 * Wraps drawn svg content into a css `url()` image.
 * Images are cached by key and size, so many equal borders are drawn only once.
 */
export function createSketch(key: string, width: number, height: number, drawContent: () => string): string {
	const sketchKey = `${width}x${height}:${key}`
	const cached = sketches.get(sketchKey)
	if (cached) {
		return cached
	}

	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}" fill="none" stroke="black" stroke-linecap="round" stroke-linejoin="round">${drawContent()}</svg>`
	const sketch = `url("data:image/svg+xml,${encodeURIComponent(svg)}")`

	if (sketches.size >= maxCachedSketches) {
		sketches.clear()
	}
	sketches.set(sketchKey, sketch)

	return sketch
}

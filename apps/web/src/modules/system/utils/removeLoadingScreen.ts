const waitForAnimations = (element: Element) =>
	Promise.all(element.getAnimations().map(animation => animation.finished))

/**
 * Fades out the loading screen from index.html and removes it.
 * Waits until the logo is written, so a fast start doesn't cut it off.
 */
export async function removeLoadingScreen() {
	const loadingScreen = document.querySelector<HTMLElement>('.loading-screen')!

	await waitForAnimations(loadingScreen.querySelector('path')!)
	loadingScreen.dataset.leaving = ''
	await waitForAnimations(loadingScreen)
	loadingScreen.remove()
}

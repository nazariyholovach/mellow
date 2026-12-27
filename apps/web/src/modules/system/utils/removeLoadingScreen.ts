const waitForAnimations = (element: Element) =>
	Promise.all(element.getAnimations().map(animation => animation.finished))

/** Lets the logo from index.html be written to the end, so a fast start doesn't cut it off. */
export const waitForLogo = () => waitForAnimations(document.querySelector('.loading-screen path')!)

/** Fades out the loading screen from index.html and removes it. */
export async function removeLoadingScreen() {
	const loadingScreen = document.querySelector<HTMLElement>('.loading-screen')!

	loadingScreen.dataset.leaving = ''
	await waitForAnimations(loadingScreen)
	loadingScreen.remove()
}

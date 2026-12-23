let isKeyboardInput = false

// Browser only: these listeners would crash server rendering
document.addEventListener('keydown', () => (isKeyboardInput = true), true)
document.addEventListener('pointerdown', () => (isKeyboardInput = false), true)

/**
 * Returns focus to the trigger after its overlay (dropdown, select) closes.
 * Avoids the outline on the trigger when closed with the mouse,
 * but keeps it when closed with the keyboard, so the user sees where they are.
 */
export function returnFocus(element: HTMLElement | null): void {
	if (document.activeElement === document.body) {
		element?.focus({ preventScroll: true, focusVisible: isKeyboardInput })
	}
}

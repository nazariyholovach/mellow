import { beforeEach, describe, expect, it, vi } from 'vitest'

import { createSceneClips } from './createSceneClips'
import { createTimeline } from './createTimeline'

const scene = document.createElementNS('http://www.w3.org/2000/svg', 'svg')
scene.getScreenCTM = vi.fn(() => new DOMMatrix())
scene.querySelectorAll = vi.fn(() => Element.prototype.querySelectorAll.call(scene, '[data-part]'))

describe('createSceneClips', () => {
	beforeEach(() => {
		scene.setAttribute('viewBox', '0 0 400 300')
	})

	it('plays the steps of a part in a fixed order, whatever their order in the markup', () => {
		scene.innerHTML = `
			<g data-part>
				<g data-step="loop" data-seconds-per-lap="2"></g>
				<g data-step="look" data-view="100 50 200 150"></g>
				<g data-step="travel"></g>
				<path data-step="color" />
			</g>
			<g data-tool></g>
		`

		const clips = createSceneClips(scene)

		expect(clips.map(({ duration }) => duration)).toEqual([0.6, 1.1, 0.5, 1.6, 60, 0.25, expect.any(Number), 3.2])
	})

	it('moves the camera to the next view', () => {
		scene.innerHTML = `
			<g data-part><g data-step="look" data-view="100 50 200 150"></g></g>
			<g data-tool></g>
		`
		const { duration, seek } = createTimeline(createSceneClips(scene))

		seek(0)
		expect(scene.getAttribute('viewBox')).toBe('0 0 400 300')

		seek(duration)
		expect(scene.getAttribute('viewBox')).toBe('100 50 200 150')
	})

	it.each([
		['hides', 'before it leaves', 0, 'hidden'],
		['shows', 'on the way', 0.5, 'inherit'],
		['hides', 'after it arrives', 1.1, 'hidden'],
	])('%s a traveler %s', (_, __, time, visibility) => {
		scene.innerHTML = `
			<g data-part><g data-step="travel"></g></g>
			<g data-tool></g>
		`
		const { seek } = createTimeline(createSceneClips(scene))

		seek(time)

		expect(scene.querySelector<SVGElement>('[data-step="travel"]')!.style.visibility).toBe(visibility)
	})

	it('starts a looping traveler over after every lap', () => {
		scene.innerHTML = `
			<g data-part><g data-step="loop" data-seconds-per-lap="2"></g></g>
			<g data-tool></g>
		`
		const { seek } = createTimeline(createSceneClips(scene))
		const traveler = scene.querySelector<SVGElement>('[data-step="loop"]')!

		seek(1)
		expect(parseFloat(traveler.style.offsetDistance)).toBeCloseTo(50)

		seek(2.5)
		expect(parseFloat(traveler.style.offsetDistance)).toBeCloseTo(25)
	})

	it.each([
		['the default pause', 'laps are short', 2, 3.2],
		['one and a half laps', 'laps are long', 10, 15],
	])('ends with %s when %s', (_, __, secondsPerLap, expected) => {
		scene.innerHTML = `
			<g data-part>
				<g data-step="loop" data-seconds-per-lap="${secondsPerLap}"></g>
				<g data-step="loop" data-seconds-per-lap="1"></g>
			</g>
			<g data-tool></g>
		`

		const clips = createSceneClips(scene)

		expect(clips.at(-1)?.duration).toBe(expected)
	})
})

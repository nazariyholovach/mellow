import { clamp, partition } from 'lodash-es'

export type Clip = {
	duration: number
	overlapsNext?: boolean
	update: (progress: number) => void
}

type Timeline = {
	duration: number
	seek: (time: number) => void
}

/**
 * Puts clips one after another, like in a video editor, and returns the total duration in seconds.
 * `seek(3)` makes the scene look the way it should at the 3rd second, so playing is just calling `seek` on every frame.
 */
export function createTimeline(clips: Clip[]): Timeline {
	let duration = 0

	const scheduled = clips.map(clip => {
		const start = duration
		duration += clip.overlapsNext ? 0 : clip.duration

		return { ...clip, start, progress: -1 }
	})

	const seek = (time: number): void => {
		const apply = (clip: (typeof scheduled)[number]): void => {
			const progress = clamp((time - clip.start) / clip.duration, 0, 1)
			if (progress !== clip.progress) {
				clip.progress = progress
				const easedProgress = (1 - Math.cos(Math.PI * progress)) / 2
				clip.update(easedProgress)
			}
		}

		const [started, upcoming] = partition(scheduled, ({ start }) => start <= time)

		// Clips share the pencil: the current clip has to be the last one that moves it, in both directions
		upcoming.reverse().forEach(apply)
		started.forEach(apply)
	}

	return { duration, seek }
}

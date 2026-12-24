import { type RefObject, useEffect, useEffectEvent, useRef } from 'react'
import { animate, frame, inView, type MotionValue } from 'motion'
import { useReducedMotion } from 'motion/react'

import { createSceneClips, createTimeline } from '@/ui/utils'

const fadeDuration = 0.7

type Options = {
	progress?: MotionValue<number>
	onProgress?: (progress: number) => void
	onFinish?: () => void
}

/**
 * Plays the drawing inside an svg while it is on screen.
 * It loops by default, plays once when `onFinish` is passed, and follows `progress` (0 to 1) instead of time when it
 * is passed, for example the scroll position.
 */
export function useScenePlayer({ progress, onProgress, onFinish }: Options): RefObject<SVGSVGElement | null> {
	const sceneRef = useRef<SVGSVGElement>(null)
	const isReducedMotion = useReducedMotion()
	const isLooped = !onFinish
	const reportProgress = useEffectEvent((value: number) => onProgress?.(value))
	const finish = useEffectEvent(() => onFinish?.())

	useEffect(() => {
		const scene = sceneRef.current!
		const cleanups: VoidFunction[] = []
		let isCancelled = false

		const play = (duration: number, show: (time: number) => void): void => {
			const end = duration + fadeDuration
			const playback = animate(0, end, {
				duration: end,
				ease: 'linear',
				autoplay: false,
				repeat: isLooped ? Infinity : 0,
				onUpdate: show,
				onComplete: finish,
			})

			const stopWatching = inView(scene, () => {
				playback.play()

				return () => playback.pause()
			})

			cleanups.push(stopWatching, () => playback.stop())
		}

		const prepare = (): void => {
			if (isCancelled) {
				return
			}

			const { duration, seek } = createTimeline(createSceneClips(scene))

			const show = (time: number): void => {
				seek(time)
				scene.style.opacity = `${Math.min(1, (duration + fadeDuration - time) / fadeDuration)}`
				reportProgress(Math.min(1, time / duration))
			}

			frame.render(() => {
				show(isReducedMotion ? duration : (progress?.get() ?? 0) * duration)
				scene.style.visibility = 'visible'
			})

			// The next preparation measures a scene that nothing has moved yet
			cleanups.push(() => seek(0))

			if (isReducedMotion) {
				return
			}

			if (progress) {
				cleanups.push(progress.on('change', value => show(value * duration)))
			} else {
				play(duration, show)
			}
		}

		// Scenes are measured only when they get close to the screen, after their font is loaded, and all together
		// before any of them is changed. Otherwise a page with many scenes freezes while it loads.
		const stopWaiting = inView(
			scene,
			() => {
				document.fonts.ready.then(() => frame.read(prepare))
			},
			{ margin: '50% 0px' },
		)

		return () => {
			isCancelled = true
			stopWaiting()
			cleanups.forEach(cleanup => cleanup())
		}
	}, [progress, isReducedMotion, isLooped])

	return sceneRef
}

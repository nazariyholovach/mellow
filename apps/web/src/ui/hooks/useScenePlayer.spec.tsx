import { act, type ReactElement } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { animate, inView, type MotionValue } from 'motion'
import { useReducedMotion } from 'motion/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { createSceneClips } from '@/ui/utils'

import { useScenePlayer } from './useScenePlayer'

vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true)

const playback = { play: vi.fn(), pause: vi.fn(), stop: vi.fn() }
const seek = vi.fn()

vi.mock('motion', () => ({
	animate: vi.fn(() => playback),
	inView: vi.fn((_, onEnter) => onEnter() ?? vi.fn()),
	frame: { read: (callback: VoidFunction) => callback(), render: (callback: VoidFunction) => callback() },
}))
vi.mock('motion/react', () => ({ useReducedMotion: vi.fn(() => false) }))
vi.mock('@/ui/utils', () => ({
	createSceneClips: vi.fn(),
	createTimeline: () => ({ duration: 10, seek }),
}))

type Props = { progress?: MotionValue<number>; onFinish?: () => void }

function TestScene({ progress, onFinish }: Props): ReactElement {
	return <svg ref={useScenePlayer({ progress, onFinish })} />
}

describe('useScenePlayer', () => {
	let root: Root
	let container: HTMLElement

	const render = (props: Props): Promise<void> => act(async () => root.render(<TestScene {...props} />))

	beforeEach(() => {
		Object.defineProperty(document, 'fonts', { configurable: true, value: { ready: Promise.resolve() } })
		container = document.createElement('div')
		root = createRoot(container)
	})

	afterEach(() => act(() => root.unmount()))

	it('is not prepared while it is far from the screen', async () => {
		vi.mocked(inView).mockImplementationOnce(() => vi.fn())

		await render({})

		expect(createSceneClips).not.toHaveBeenCalled()
	})

	it('follows progress instead of time', async () => {
		const stopFollowing = vi.fn()
		const progress = { get: () => 0.5, on: vi.fn<MotionValue<number>['on']>(() => stopFollowing) }
		await render({ progress: progress as unknown as MotionValue<number> })
		expect(seek).toHaveBeenLastCalledWith(5)

		const follow = progress.on.mock.lastCall![1]
		follow(0.8)

		expect(seek).toHaveBeenLastCalledWith(8)
		expect(animate).not.toHaveBeenCalled()

		act(() => root.unmount())
		expect(stopFollowing).toHaveBeenCalledOnce()
		root = createRoot(container)
	})

	it('plays only while the scene is on screen', async () => {
		await render({})
		expect(playback.play).toHaveBeenCalledOnce()
		expect(playback.pause).not.toHaveBeenCalled()

		const leaveScreen = vi.mocked(inView).mock.results.at(-1)!.value
		leaveScreen()

		expect(playback.pause).toHaveBeenCalledOnce()
	})

	it.each([
		['loops without onFinish', undefined, Infinity],
		['plays once with onFinish', vi.fn(), 0],
	])('%s', async (_, onFinish, repeat) => {
		await render({ onFinish })

		expect(animate).toHaveBeenCalledWith(0, expect.any(Number), expect.objectContaining({ repeat }))
	})

	it('shows the finished drawing when motion is reduced', async () => {
		vi.mocked(useReducedMotion).mockReturnValueOnce(true)

		await render({})

		expect(seek).toHaveBeenCalledExactlyOnceWith(10)
		expect(animate).not.toHaveBeenCalled()
	})

	it('keeps playing when the parent renders again', async () => {
		await render({ onFinish: () => undefined })
		vi.mocked(animate).mockClear()

		await render({ onFinish: () => undefined })

		expect(playback.stop).not.toHaveBeenCalled()
		expect(animate).not.toHaveBeenCalled()
	})

	it('stops on unmount', async () => {
		await render({})
		act(() => root.unmount())

		expect(playback.stop).toHaveBeenCalledOnce()
		root = createRoot(container)
	})

	it('does not start after unmount', async () => {
		act(() => root.render(<TestScene />))
		act(() => root.unmount())
		await Promise.resolve()

		expect(animate).not.toHaveBeenCalled()
		root = createRoot(container)
	})
})

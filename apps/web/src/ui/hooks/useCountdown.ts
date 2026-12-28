import { useSyncExternalStore } from 'react'

const subscribe = (onTick: VoidFunction) => {
	const interval = setInterval(onTick, 500)

	return () => clearInterval(interval)
}

export function useCountdown(until: string) {
	return useSyncExternalStore(subscribe, () => Math.max(0, Math.ceil((Date.parse(until) - Date.now()) / 1000)))
}

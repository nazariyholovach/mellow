/*
 * Step: distance from the start of one mark to the next
 *   small  - - - - - -
 *   big    -   -   -
 *
 * Inset: empty space on both sides of a mark
 *   small  ---- ---- ----
 *   big     --   --   --
 */
const dashStep = 15
const dashInset = 3
const dotStep = 8

export const variants = {
	pencil: {
		strokeWidth: 1.6,
		getLines: (length: number) => [[2, length - 2, 0]],
	},
	dashed: {
		strokeWidth: 1.8,
		getLines: (length: number) => {
			const count = Math.max(1, Math.round(length / dashStep))
			const step = length / count

			return Array.from({ length: count }, (_, index) => [index * step + dashInset, (index + 1) * step - dashInset, 0])
		},
	},
	dotted: {
		strokeWidth: 2.5,
		getLines: (length: number) => {
			const count = Math.max(1, Math.round(length / dotStep))
			const step = length / count

			return Array.from({ length: count }, (_, index) => {
				const x = (index + 0.5) * step + Math.cos(index * 7) * 0.6
				const y = Math.sin(index * 5) * 0.5

				return [x, x + 0.4, y]
			})
		},
	},
} as const

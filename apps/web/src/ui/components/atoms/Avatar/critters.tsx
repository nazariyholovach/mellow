import type { ReactElement } from 'react'

import styles from './Avatar.module.css'

export const ink = '#24242d'
const paper = '#fcfaf8'
const white = '#fff'
const blush = '#ffe4f0'
const petal = '#ffd2e6'
const lilac = '#ddd0ff'
const mint = '#c9f0dc'
const sun = '#ffe08a'
const sky = '#d6ebff'
const latte = '#f5dcc4'
const tan = '#e3b98f'
const pink = '#ff4f9a'
const cheekPink = '#ff7fb5'
const violet = '#9d84ff'
const green = '#3fbf8a'
const amber = '#ffbf3c'

const smile = <path className={styles.line} d="M18.5 27.5q1.5 1.6 3 0" />

const bodyIn = (color: string): ReactElement => <rect fill={color} x={9} y={13} width={22} height={27} rx={9.5} />

const eyesAt = (y: number): ReactElement => (
	<>
		<circle className={styles.eye} cx={16.5} cy={y} r={1.5} />
		<circle className={styles.eye} cx={23.5} cy={y} r={1.5} />
	</>
)

const cheeksAt = (y: number): ReactElement => (
	<>
		<ellipse fill={cheekPink} opacity={0.6} stroke="none" cx={12.5} cy={y} rx={2} ry={1.2} />
		<ellipse fill={cheekPink} opacity={0.6} stroke="none" cx={27.5} cy={y} rx={2} ry={1.2} />
	</>
)

const face = (
	<>
		{eyesAt(23.5)}
		{cheeksAt(27.5)}
		{smile}
	</>
)

export const critters = {
	cat: {
		label: 'Mello cat',
		background: petal,
		drawing: (
			<>
				<path fill={paper} d="M10.5 18l1-10.5 6.5 6zM29.5 18l-1-10.5-6.5 6z" />
				<path fill={cheekPink} opacity={0.6} stroke="none" d="M12.6 11l.4 3.4 2.4-1.8zM27.4 11l-.4 3.4-2.4-1.8z" />
				{bodyIn(paper)}
				{face}
			</>
		),
	},
	dog: {
		label: 'Mello dog',
		background: sun,
		drawing: (
			<>
				{bodyIn(paper)}
				<ellipse fill={latte} stroke="none" cx={23.8} cy={23} rx={3.4} ry={3} />
				{eyesAt(23.5)}
				{cheeksAt(28)}
				<ellipse className={styles.spot} cx={20} cy={26.3} rx={1.8} ry={1.3} />
				<path className={styles.line} d="M20 27.5v1.1M18 28.6q2 1.5 4 0" />
				<path fill={pink} strokeWidth={1.1} d="M19.3 29.2q.7 1.9 1.4 0" />
				<ellipse fill={tan} cx={10} cy={20} rx={3.3} ry={6.8} transform="rotate(20 10 20)" />
				<ellipse fill={tan} cx={30} cy={20} rx={3.3} ry={6.8} transform="rotate(-20 30 20)" />
			</>
		),
	},
	bear: {
		label: 'Mello bear',
		background: blush,
		drawing: (
			<>
				<circle fill={latte} cx={12.5} cy={14} r={3.8} />
				<circle fill={latte} cx={27.5} cy={14} r={3.8} />
				{bodyIn(latte)}
				{eyesAt(22.5)}
				<ellipse fill={paper} strokeWidth={1.3} cx={20} cy={27} rx={4} ry={3} />
				<ellipse className={styles.spot} cx={20} cy={25.9} rx={1.4} ry={1} />
				<path className={styles.line} d="M20 26.8v1.5" />
			</>
		),
	},
	frog: {
		label: 'Mello frog',
		background: sky,
		drawing: (
			<>
				<circle fill={mint} cx={14.5} cy={13} r={4.4} />
				<circle fill={mint} cx={25.5} cy={13} r={4.4} />
				{bodyIn(mint)}
				<circle className={styles.eye} cx={14.5} cy={12.6} r={1.8} />
				<circle className={styles.eye} cx={25.5} cy={12.6} r={1.8} />
				{cheeksAt(26.5)}
				<path className={styles.line} d="M15 24.5q5 4 10 0" />
			</>
		),
	},
	chick: {
		label: 'Mello chick',
		background: sky,
		drawing: (
			<>
				<path className={styles.line} d="M20 13.5q-3-5 0-7.5M20 13.5q2-4 5.5-3.5" />
				{bodyIn(sun)}
				{eyesAt(23)}
				{cheeksAt(27)}
				<path fill={amber} strokeWidth={1.1} d="M18.4 26l1.6 2.6 1.6-2.6z" />
			</>
		),
	},
	imp: {
		label: 'Mello imp',
		background: lilac,
		drawing: (
			<>
				<path fill={pink} d="M12.5 16q-3-6 0-10 .5 5 4 7.5zM27.5 16q3-6 0-10-.5 5-4 7.5z" />
				{bodyIn(paper)}
				{eyesAt(23.5)}
				{cheeksAt(27.5)}
				<path className={styles.line} d="M17.5 27q2.5 2.5 5 0" />
				<path fill={paper} strokeWidth={1.1} d="M18.4 27.6l.7 1.4.7-1" />
			</>
		),
	},
	unicorn: {
		label: 'Mello unicorn',
		background: petal,
		drawing: (
			<>
				<path fill={amber} d="M17.6 14L20 3l2.4 11z" />
				<path className={styles.thin} d="M18.8 9.5l2.6-.8M18.2 12l3.4-1" />
				{bodyIn(paper)}
				{face}
				<path fill="none" stroke={violet} strokeWidth={2.6} d="M27 15q5 1 5 7" />
				<path fill="none" stroke={pink} strokeWidth={2.4} d="M28.5 13.5q4 .5 5 4" />
			</>
		),
	},
	deer: {
		label: 'Mello deer',
		background: mint,
		drawing: (
			<>
				<path
					className={styles.line}
					d="M14.5 14V7.5M14.5 10l-3.5-3M14.5 10.5l2.5-3.5M25.5 14V7.5M25.5 10l3.5-3M25.5 10.5L23 7"
				/>
				{bodyIn(latte)}
				{face}
				<circle fill={white} stroke="none" cx={13.5} cy={18.5} r={1} />
				<circle fill={white} stroke="none" cx={27} cy={17.5} r={0.9} />
				<circle fill={white} stroke="none" cx={25} cy={34} r={1.1} />
			</>
		),
	},
	alien: {
		label: 'Mello alien',
		background: lilac,
		drawing: (
			<>
				<path className={styles.line} d="M15.5 13.5l-3-7M24.5 13.5l3-7" />
				{bodyIn(mint)}
				<circle className={styles.eye} cx={15.5} cy={22.5} r={1.5} />
				<circle className={styles.eye} cx={20} cy={21} r={1.5} />
				<circle className={styles.eye} cx={24.5} cy={22.5} r={1.5} />
				{smile}
				<circle fill={pink} cx={12.5} cy={6.5} r={2.2} />
				<circle fill={pink} cx={27.5} cy={6.5} r={2.2} />
			</>
		),
	},
	panda: {
		label: 'Mello panda',
		background: mint,
		drawing: (
			<>
				<circle fill={ink} cx={12.5} cy={14} r={3.8} />
				<circle fill={ink} cx={27.5} cy={14} r={3.8} />
				{bodyIn(paper)}
				<ellipse className={styles.spot} cx={16} cy={23} rx={2.5} ry={3.2} transform="rotate(25 16 23)" />
				<ellipse className={styles.spot} cx={24} cy={23} rx={2.5} ry={3.2} transform="rotate(-25 24 23)" />
				<circle className={styles.eye} style={{ fill: white }} cx={16.3} cy={22.6} r={1} />
				<circle className={styles.eye} style={{ fill: white }} cx={23.7} cy={22.6} r={1} />
				{cheeksAt(28)}
				<path className={styles.line} d="M18.5 28q1.5 1.6 3 0" />
			</>
		),
	},
	ghost: {
		label: 'Mello ghost',
		background: sky,
		drawing: (
			<>
				<path fill={paper} d="M9 33V22a11 11 0 0 1 22 0v11l-3.67-2.5-3.67 2.5-3.66-2.5-3.66 2.5-3.67-2.5z" />
				{eyesAt(21)}
				{cheeksAt(25)}
				<ellipse className={styles.spot} cx={20} cy={26} rx={1.4} ry={1.8} />
			</>
		),
	},
	sprout: {
		label: 'Mello sprout',
		background: sun,
		drawing: (
			<>
				<path className={styles.line} d="M20 13V7" />
				{bodyIn(paper)}
				{face}
				<path fill={green} strokeWidth={1.1} d="M20 8.5q5-5 8.5-.5-4 3.5-8.5.5zM20 9.5q-4-4-7.5-.5 3.5 3 7.5.5z" />
			</>
		),
	},
} as const

export type Critter = keyof typeof critters

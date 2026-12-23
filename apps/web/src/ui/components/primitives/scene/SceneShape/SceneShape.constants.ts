export const shapes = {
	box: {
		silhouette: 'M-52-40H52a16 16 0 0 1 16 16V24a16 16 0 0 1-16 16H-52a16 16 0 0 1-16-16V-24a16 16 0 0 1 16-16',
		details: '',
		labelY: 8,
	},
	circle: {
		silhouette: 'M0-48a48 48 0 0 1 0 96 48 48 0 0 1 0-96',
		details: '',
		labelY: 8,
	},
	browser: {
		silhouette: 'M-56-48H56a12 12 0 0 1 12 12V36a12 12 0 0 1-12 12H-56a12 12 0 0 1-12-12V-36a12 12 0 0 1 12-12',
		details: 'M-68-24H68M-56-36h3m9 0h3m9 0h3',
		labelY: 20,
	},
	database: {
		silhouette: 'M-56-34a56 16 0 0 1 112 0V34a56 16 0 0 1-112 0V-34',
		details: 'M-56-34a56 16 0 0 0 112 0M-56 0a56 16 0 0 0 112 0',
		labelY: 38,
	},
	document: {
		silhouette: 'M-46-56H24L46-34V56H-46V-56',
		details: 'M24-56v22H46M-30-32H4M-30-16H26',
		labelY: 24,
	},
	cloud: {
		silhouette: 'M-50 34C-84 34-82-8-52-10-52-46-4-54 8-28 32-48 68-28 54-4 86-4 82 34 52 34H-50',
		details: '',
		labelY: 16,
	},
	sun: {
		silhouette: 'M0-46a46 46 0 0 1 0 92 46 46 0 0 1 0-92',
		details: 'M0-58V-72M41-41 51-51M58 0H72M41 41 51 51M0 58V72M-41 41-51 51M-58 0H-72M-41-41-51-51',
		labelY: 8,
	},
	leaf: {
		silhouette: 'M-70 24C-50-52 34-62 72-36 62 34-14 66-70 24',
		details: 'M-70 24l-16 12M22-22Q38-30 56-33',
		labelY: 9,
	},
	person: {
		silhouette: 'M-44 30C-44-4-24-8-12-12-34-30-20-58 0-58 20-58 34-30 12-12 24-8 44-4 44 30H-44',
		details: '',
		labelY: 56,
	},
} as const

const spacingProperties =
	'/^(margin|padding|gap|row-gap|column-gap|inset|top|right|bottom|left|width|height|min-width|min-height|max-width|max-height)(-.+)?$/'
const rawLength = '/^-?\\d*\\.?\\d+(px|rem|em)\\b/'
const rawTime = '/\\b\\d*\\.?\\d+m?s\\b/'

export default {
	extends: ['stylelint-config-standard'],
	referenceFiles: ['apps/web/src/ui/styles/tokens/*.css'],
	ignoreFiles: ['**/dist/**', '**/node_modules/**'],
	rules: {
		'import-notation': 'string',
		'at-rule-empty-line-before': null,
		'custom-property-empty-line-before': null,
		'no-unknown-custom-properties': true,
		'color-no-hex': true,
		'function-disallowed-list': ['rgb', 'rgba', 'hsl', 'hsla', 'hwb', 'oklch', 'cubic-bezier'],
		'declaration-property-value-disallowed-list': {
			[spacingProperties]: [rawLength],
			'/^(transition|animation)(-duration|-delay)?$/': [rawTime],
			'/^(transition|animation)(-timing-function)?$/': [
				'/\\b(ease|ease-in|ease-out|ease-in-out|linear)\\b/',
			],
		},
	},
	overrides: [
		{
			files: ['**/styles/tokens/**/*.css'],
			rules: {
				'color-no-hex': null,
				'function-disallowed-list': null,
				'declaration-property-value-disallowed-list': null,
			},
		},
	],
}
